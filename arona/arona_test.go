package arona_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"
	"sync/atomic"

	"github.com/arisu-archive/arona-protos/protos"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/arisu-archive/go-arona/arona"
)

var _ = Describe("Request cancellation", func() {
	It("propagates the request context through Client.Do", func() {
		ctx, cancel := context.WithCancel(context.Background())
		DeferCleanup(cancel)

		transportErr := errors.New("request context was not canceled")
		client := arona.NewClient(nil, &http.Client{
			Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
				cancel()
				select {
				case <-req.Context().Done():
					return nil, req.Context().Err()
				default:
					return nil, transportErr
				}
			}),
		})

		client.GatewayURL = &url.URL{Scheme: "https", Host: "example.invalid"}
		request, err := client.R().WithGatewayBypass().Gateway(
			ctx,
			protos.Protocol_Queuing_GetTicket,
			arona.QueuingGetTicketRequestWrapper{
				QueuingGetTicketRequest: &protos.QueuingGetTicketRequest{},
			},
		)
		Expect(err).NotTo(HaveOccurred())

		_, err = client.Do(request, nil)
		Expect(errors.Is(err, context.Canceled)).To(BeTrue(), "Client.Do() error = %v", err)
	})
})

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

type capturedRequest struct {
	Checksum        uint32
	EncodedProtocol uint32
	PayloadJSON     []byte
}

func decodeMultipartRequest(req *http.Request, xorKey byte) (capturedRequest, error) {
	rawBody, err := io.ReadAll(req.Body)
	if err != nil {
		return capturedRequest{}, fmt.Errorf("read request body: %w", err)
	}
	mediaType, params, err := mime.ParseMediaType(req.Header.Get("Content-Type"))
	if err != nil {
		return capturedRequest{}, fmt.Errorf("parse content-type: %w", err)
	}
	if mediaType != "multipart/form-data" {
		return capturedRequest{}, fmt.Errorf("unexpected media type %q", mediaType)
	}

	partData, err := readMultipartField(rawBody, params["boundary"], "mx")
	if err != nil {
		return capturedRequest{}, err
	}
	if len(partData) < 10 {
		return capturedRequest{}, fmt.Errorf("packet too short: %d", len(partData))
	}

	checksum := binary.LittleEndian.Uint32(partData[0:4])
	encodedProtocol := binary.LittleEndian.Uint32(partData[4:8])
	keyLen := int(partData[8])
	ivLen := int(partData[9])
	offset := 10
	if len(partData) < offset+keyLen+ivLen {
		return capturedRequest{}, fmt.Errorf("packet truncated for keys: len=%d keyLen=%d ivLen=%d", len(partData), keyLen, ivLen)
	}
	offset += keyLen + ivLen

	payloadJSON, err := decodeWirePayload(partData[offset:], xorKey)
	if err != nil {
		return capturedRequest{}, err
	}

	return capturedRequest{
		Checksum:        checksum,
		EncodedProtocol: encodedProtocol,
		PayloadJSON:     payloadJSON,
	}, nil
}

func readMultipartField(rawBody []byte, boundary, fieldName string) ([]byte, error) {
	mr := multipart.NewReader(bytes.NewReader(rawBody), boundary)
	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("multipart field %q not found", fieldName)
		}
		if err != nil {
			return nil, fmt.Errorf("read multipart: %w", err)
		}
		if part.FormName() == fieldName {
			data, readErr := io.ReadAll(part)
			_ = part.Close()
			if readErr != nil {
				return nil, fmt.Errorf("read multipart field %q: %w", fieldName, readErr)
			}
			return data, nil
		}
		_ = part.Close()
	}
}

func decodeWirePayload(xorPayload []byte, xorKey byte) ([]byte, error) {
	unxored := make([]byte, len(xorPayload))
	for i, b := range xorPayload {
		unxored[i] = b ^ xorKey
	}
	if len(unxored) < 4 {
		return nil, fmt.Errorf("unxored payload too short: %d", len(unxored))
	}
	expectedLen := binary.LittleEndian.Uint32(unxored[:4])
	gz, err := gzip.NewReader(bytes.NewReader(unxored[4:]))
	if err != nil {
		return nil, fmt.Errorf("open gzip payload: %w", err)
	}
	decompressed, err := io.ReadAll(gz)
	_ = gz.Close()
	if err != nil {
		return nil, fmt.Errorf("read gzip payload: %w", err)
	}
	if uint32(len(decompressed)) != expectedLen {
		return nil, fmt.Errorf("decompressed length %d != header length %d", len(decompressed), expectedLen)
	}
	return decompressed, nil
}

func aesCBCEncrypt(plaintext, key, iv []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	padLen := block.BlockSize() - len(plaintext)%block.BlockSize()
	padded := append(append([]byte(nil), plaintext...), bytes.Repeat([]byte{byte(padLen)}, padLen)...)
	ciphertext := make([]byte, len(padded))
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(ciphertext, padded)
	return ciphertext, nil
}

func encryptResponseBody(plaintext, key, iv []byte) ([]byte, error) {
	ciphertext, err := aesCBCEncrypt(plaintext, key, iv)
	if err != nil {
		return nil, err
	}
	return []byte(base64.StdEncoding.EncodeToString(ciphertext)), nil
}

func gzipBytes(data []byte) ([]byte, error) {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	if _, err := gz.Write(data); err != nil {
		return nil, err
	}
	if err := gz.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func marshalResponseData(protocol string, packet any) ([]byte, error) {
	packetBytes, err := json.Marshal(packet)
	if err != nil {
		return nil, err
	}
	return json.Marshal(arona.ResponseData{
		Protocol: protocol,
		Packet:   string(packetBytes),
	})
}

type trackingBody struct {
	reader     io.Reader
	closeCount atomic.Int32
}

func newTrackingBody(data []byte) *trackingBody {
	return &trackingBody{reader: bytes.NewReader(data)}
}

func newTrackingReaderBody(r io.Reader) *trackingBody {
	return &trackingBody{reader: r}
}

func (b *trackingBody) Read(p []byte) (int, error) {
	return b.reader.Read(p)
}

func (b *trackingBody) Close() error {
	b.closeCount.Add(1)
	return nil
}

func (b *trackingBody) CloseCount() int32 {
	return b.closeCount.Load()
}

type errReader struct {
	prefix []byte
	err    error
	sent   bool
}

func (r *errReader) Read(p []byte) (int, error) {
	if !r.sent && len(r.prefix) > 0 {
		n := copy(p, r.prefix)
		r.prefix = r.prefix[n:]
		if len(r.prefix) == 0 {
			r.sent = true
		}
		return n, nil
	}
	return 0, r.err
}

type recordingJSONSerializer struct {
	base             arona.DefaultJSONSerializer
	serializeCalls   atomic.Int32
	deserializeCalls atomic.Int32
}

func (s *recordingJSONSerializer) Serialize(v any, indent string) ([]byte, error) {
	s.serializeCalls.Add(1)
	return s.base.Serialize(v, indent)
}

func (s *recordingJSONSerializer) Deserialize(data []byte, v any) error {
	s.deserializeCalls.Add(1)
	return s.base.Deserialize(data, v)
}

func (s *recordingJSONSerializer) DeserializeReader(r io.Reader, v any) error {
	return s.base.DeserializeReader(r, v)
}

func newTestSession(accountID, requestCount int64) *arona.UserSession {
	return &arona.UserSession{
		SessionKey: &protos.SessionKey{
			AccountServerId: accountID,
			MxToken:         "synthetic-token",
		},
		RequestCount: requestCount,
	}
}

func int32Ptr(v int32) *int32 {
	return &v
}

func int64Ptr(v int64) *int64 {
	return &v
}
