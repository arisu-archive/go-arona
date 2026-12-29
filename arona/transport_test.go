package arona_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"sync/atomic"

	"github.com/arisu-archive/arona-protos/protos"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/arisu-archive/go-arona/v2/arona"
)

var _ = Describe("HTTP response lifecycle", func() {
	newGameRequest := func(client *arona.Client, session *arona.UserSession) *arona.Request {
		req, err := client.R().WithSession(session).Game(
			context.Background(),
			protos.Protocol_Arena_DailyReward,
			arona.ArenaDailyRewardRequestWrapper{
				ArenaDailyRewardRequest: &protos.ArenaDailyRewardRequest{},
			},
		)
		Expect(err).NotTo(HaveOccurred())
		return req
	}

	newClientWithResponse := func(body io.ReadCloser, contentEncoding string) *arona.Client {
		return arona.NewClient(nil, &http.Client{
			Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
				defer req.Body.Close()
				header := make(http.Header)
				if contentEncoding != "" {
					header.Set("Content-Encoding", contentEncoding)
				}
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     header,
					Body:       body,
				}, nil
			}),
		}).WithServer(arona.ServerTaiwan)
	}

	It("closes the original body once on plain JSON responses and increments RequestCount", func() {
		responseBytes := marshalResponseData("Arena_DailyReward", &protos.ArenaDailyRewardResponse{
			ResponsePacket: protos.ResponsePacket{ServerTimeTicks: 250},
		})

		rawBody := newTrackingBody(responseBytes)
		client := newClientWithResponse(rawBody, "")

		session := newTestSession(2001, 5)
		var out protos.ArenaDailyRewardResponse
		_, err := client.Do(newGameRequest(client, session), &out)
		Expect(err).NotTo(HaveOccurred())
		Expect(out.ServerTimeTicks).To(Equal(int64(250)))
		Expect(rawBody.CloseCount()).To(Equal(int32(1)))
		Expect(session.RequestCount).To(Equal(int64(6)))
	})

	It("closes the original body once on gzip responses and decodes payload", func() {
		responseBytes := marshalResponseData("Arena_DailyReward", &protos.ArenaDailyRewardResponse{
			ResponsePacket: protos.ResponsePacket{ServerTimeTicks: 500},
		})
		rawBody := newTrackingBody(gzipBytes(responseBytes))
		client := newClientWithResponse(rawBody, "gzip")

		session := newTestSession(2002, 10)
		var out protos.ArenaDailyRewardResponse
		_, err := client.Do(newGameRequest(client, session), &out)
		Expect(err).NotTo(HaveOccurred())
		Expect(out.ServerTimeTicks).To(Equal(int64(500)))
		Expect(rawBody.CloseCount()).To(Equal(int32(1)))
		Expect(session.RequestCount).To(Equal(int64(11)))
	})

	It("closes the original body once and does not increment RequestCount on invalid gzip header", func() {
		rawBody := newTrackingBody([]byte("not-a-gzip-stream"))
		client := newClientWithResponse(rawBody, "gzip")

		session := newTestSession(2003, 7)
		var out protos.ArenaDailyRewardResponse
		_, err := client.Do(newGameRequest(client, session), &out)
		Expect(err).To(HaveOccurred())
		Expect(rawBody.CloseCount()).To(Equal(int32(1)))
		Expect(session.RequestCount).To(Equal(int64(7)))
	})

	It("closes the original body once and still increments RequestCount when plain read fails after valid gzip header", func() {
		responseBytes := marshalResponseData("Arena_DailyReward", &protos.ArenaDailyRewardResponse{
			ResponsePacket: protos.ResponsePacket{ServerTimeTicks: 700},
		})
		compressed := gzipBytes(responseBytes)

		readErr := errors.New("stream interrupted after gzip header")
		// Provide enough prefix bytes for gzip.NewReader to read the valid 10-byte gzip header,
		// then fail mid-stream during io.ReadAll.
		rawBody := &trackingBody{reader: &errReader{
			prefix: compressed[:12],
			err:    readErr,
		}}
		client := newClientWithResponse(rawBody, "gzip")

		session := newTestSession(2004, 12)
		var out protos.ArenaDailyRewardResponse
		_, err := client.Do(newGameRequest(client, session), &out)
		Expect(errors.Is(err, readErr)).To(BeTrue(), "expected read error, got %v", err)
		Expect(rawBody.CloseCount()).To(Equal(int32(1)))
		Expect(session.RequestCount).To(Equal(int64(13)))
	})

	It("closes the original body once on encrypted responses and increments RequestCount after decrypt", func() {
		aesKey := []byte("0123456789abcdef")
		aesIV := []byte("fedcba9876543210")

		responseBytes := marshalResponseData("Arena_DailyReward", &protos.ArenaDailyRewardResponse{
			ResponsePacket: protos.ResponsePacket{ServerTimeTicks: 999},
		})
		rawBody := newTrackingBody(encryptResponseBody(responseBytes, aesKey, aesIV))
		client := newClientWithResponse(rawBody, "")

		session := newTestSession(2005, 20)
		session.ClientKeyBundle = arona.AESKeyBundle{Key: aesKey, IV: aesIV}
		session.ServerKeyBundle = arona.AESKeyBundle{Key: []byte("server-key"), IV: []byte("server-iv")}

		var out protos.ArenaDailyRewardResponse
		_, err := client.Do(newGameRequest(client, session), &out)
		Expect(err).NotTo(HaveOccurred())
		Expect(out.ServerTimeTicks).To(Equal(int64(999)))
		Expect(rawBody.CloseCount()).To(Equal(int32(1)))
		Expect(session.RequestCount).To(Equal(int64(21)))
	})

	It("closes the original body once on gzip-compressed encrypted responses", func() {
		aesKey := []byte("0123456789abcdef")
		aesIV := []byte("fedcba9876543210")

		responseBytes := marshalResponseData("Arena_DailyReward", &protos.ArenaDailyRewardResponse{
			ResponsePacket: protos.ResponsePacket{ServerTimeTicks: 1234},
		})
		encodedBody := encryptResponseBody(responseBytes, aesKey, aesIV)
		rawBody := newTrackingBody(gzipBytes(encodedBody))
		client := newClientWithResponse(rawBody, "gzip")

		session := newTestSession(2008, 50)
		session.ClientKeyBundle = arona.AESKeyBundle{Key: aesKey, IV: aesIV}
		session.ServerKeyBundle = arona.AESKeyBundle{Key: []byte("server-key"), IV: []byte("server-iv")}

		var out protos.ArenaDailyRewardResponse
		_, err := client.Do(newGameRequest(client, session), &out)
		Expect(err).NotTo(HaveOccurred())
		Expect(out.ServerTimeTicks).To(Equal(int64(1234)))
		Expect(rawBody.CloseCount()).To(Equal(int32(1)))
		Expect(session.RequestCount).To(Equal(int64(51)))
	})

	It("closes the original body once and does not increment RequestCount on encrypted decode failures", func() {
		aesKey := []byte("0123456789abcdef")
		aesIV := []byte("fedcba9876543210")

		// Build a 16-byte ciphertext whose CBC decryption ends with 0xFF (invalid PKCS7 padding).
		block, err := aes.NewCipher(aesKey)
		Expect(err).NotTo(HaveOccurred())
		badPaddingPlain := bytes.Repeat([]byte{0xFF}, aes.BlockSize)
		badPaddingCipher := make([]byte, aes.BlockSize)
		cipher.NewCBCEncrypter(block, aesIV).CryptBlocks(badPaddingCipher, badPaddingPlain)
		badPaddingBody := []byte(base64.StdEncoding.EncodeToString(badPaddingCipher))

		readErr := errors.New("encrypted body read failed")
		cases := []struct {
			name    string
			newBody func() *trackingBody
		}{
			{
				name: "read error",
				newBody: func() *trackingBody {
					return &trackingBody{reader: &errReader{err: readErr}}
				},
			},
			{
				name: "invalid base64",
				newBody: func() *trackingBody {
					return newTrackingBody([]byte("%%%not-base64%%%"))
				},
			},
			{
				name: "invalid padding decryption failure",
				newBody: func() *trackingBody {
					return newTrackingBody(badPaddingBody)
				},
			},
		}

		for _, tc := range cases {
			rawBody := tc.newBody()
			client := newClientWithResponse(rawBody, "")

			session := newTestSession(2006, 30)
			session.ClientKeyBundle = arona.AESKeyBundle{Key: aesKey, IV: aesIV}
			session.ServerKeyBundle = arona.AESKeyBundle{Key: []byte("server-key"), IV: []byte("server-iv")}

			var out protos.ArenaDailyRewardResponse
			_, doErr := client.Do(newGameRequest(client, session), &out)
			Expect(doErr).To(HaveOccurred(), "case %s should fail", tc.name)
			Expect(rawBody.CloseCount()).To(Equal(int32(1)), "case %s should close raw body once", tc.name)
			Expect(session.RequestCount).To(Equal(int64(30)), "case %s should not increment RequestCount", tc.name)
		}
	})

	It("closes the original body once on gzip API error responses and preserves InvalidSessionError", func() {
		responseBytes := marshalResponseData("Error", &protos.ErrorPacket{
			ErrorCode: protos.WebAPIErrorCode_InvalidSession,
			Reason:    "session expired",
		})
		rawBody := newTrackingBody(gzipBytes(responseBytes))
		client := newClientWithResponse(rawBody, "gzip")

		session := newTestSession(2007, 40)
		var out protos.ArenaDailyRewardResponse
		_, err := client.Do(newGameRequest(client, session), &out)
		Expect(err).To(HaveOccurred())

		var invalidSessionErr *arona.InvalidSessionError
		Expect(errors.As(err, &invalidSessionErr)).To(BeTrue(), "expected InvalidSessionError, got %v", err)
		Expect(invalidSessionErr.Code()).To(Equal(protos.WebAPIErrorCode_InvalidSession))
		Expect(rawBody.CloseCount()).To(Equal(int32(1)))
		Expect(session.RequestCount).To(Equal(int64(41)))
	})

	It("closes the original body once and increments RequestCount on plain read failure", func() {
		readErr := errors.New("plain body read failed")
		rawBody := &trackingBody{reader: &errReader{err: readErr}}
		client := newClientWithResponse(rawBody, "")

		session := newTestSession(2009, 60)
		var out protos.ArenaDailyRewardResponse
		_, err := client.Do(newGameRequest(client, session), &out)
		Expect(errors.Is(err, readErr)).To(BeTrue(), "expected read error, got %v", err)
		Expect(rawBody.CloseCount()).To(Equal(int32(1)))
		Expect(session.RequestCount).To(Equal(int64(61)))
	})

	It("returns ErrWebAPIError without InvalidSessionError for non-session API errors and closes raw body once", func() {
		responseBytes := marshalResponseData("Error", &protos.ErrorPacket{
			ErrorCode: protos.WebAPIErrorCode_InternalServerError,
			Reason:    "internal failure",
		})

		rawBody := newTrackingBody(responseBytes)
		client := newClientWithResponse(rawBody, "")

		session := newTestSession(2010, 70)
		var out protos.ArenaDailyRewardResponse
		_, err := client.Do(newGameRequest(client, session), &out)
		Expect(err).To(HaveOccurred())

		var invalidSessionErr *arona.InvalidSessionError
		Expect(errors.As(err, &invalidSessionErr)).To(BeFalse())

		var webAPIErr *arona.ErrWebAPIError
		Expect(errors.As(err, &webAPIErr)).To(BeTrue(), "expected ErrWebAPIError, got %v", err)
		Expect(webAPIErr.Code()).To(Equal(protos.WebAPIErrorCode_InternalServerError))
		Expect(webAPIErr.Packet.Reason).To(Equal("internal failure"))
		Expect(rawBody.CloseCount()).To(Equal(int32(1)))
		Expect(session.RequestCount).To(Equal(int64(71)))
	})

	It("closes the original body once on response JSON deserialization failures", func() {
		cases := []struct {
			name string
			body []byte
		}{
			{
				name: "invalid response envelope JSON",
				body: []byte("{not-json"),
			},
			{
				name: "invalid response packet JSON",
				body: []byte(`{"Protocol":"Arena_DailyReward","Packet":"{broken"}`),
			},
			{
				name: "invalid error packet JSON",
				body: []byte(`{"Protocol":"Error","Packet":"{broken"}`),
			},
		}

		for _, tc := range cases {
			rawBody := newTrackingBody(tc.body)
			client := newClientWithResponse(rawBody, "")

			session := newTestSession(2011, 80)
			var out protos.ArenaDailyRewardResponse
			_, err := client.Do(newGameRequest(client, session), &out)
			Expect(err).To(HaveOccurred(), "case %s should fail", tc.name)
			Expect(rawBody.CloseCount()).To(Equal(int32(1)), "case %s should close raw body once", tc.name)
			Expect(session.RequestCount).To(Equal(int64(81)), "case %s should increment RequestCount", tc.name)
		}
	})

	It("keeps the original body closed once even when the caller also closes Response.Body", func() {
		responseBytes := marshalResponseData("Arena_DailyReward", &protos.ArenaDailyRewardResponse{
			ResponsePacket: protos.ResponsePacket{ServerTimeTicks: 321},
		})

		rawBody := newTrackingBody(responseBytes)
		client := newClientWithResponse(rawBody, "")

		session := newTestSession(2012, 90)
		var out protos.ArenaDailyRewardResponse
		resp, err := client.Do(newGameRequest(client, session), &out)
		Expect(err).NotTo(HaveOccurred())
		Expect(resp).NotTo(BeNil())
		Expect(resp.Body.Close()).To(Succeed())
		Expect(out.ServerTimeTicks).To(Equal(int64(321)))
		Expect(rawBody.CloseCount()).To(Equal(int32(1)))
		Expect(session.RequestCount).To(Equal(int64(91)))
	})
})

func encryptResponseBody(plaintext, key, iv []byte) []byte {
	GinkgoHelper()

	block, err := aes.NewCipher(key)
	Expect(err).NotTo(HaveOccurred())

	padLen := block.BlockSize() - len(plaintext)%block.BlockSize()
	padded := append(append([]byte(nil), plaintext...), bytes.Repeat([]byte{byte(padLen)}, padLen)...)
	ciphertext := make([]byte, len(padded))
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(ciphertext, padded)
	return []byte(base64.StdEncoding.EncodeToString(ciphertext))
}

func gzipBytes(data []byte) []byte {
	GinkgoHelper()

	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	_, err := gz.Write(data)
	Expect(err).NotTo(HaveOccurred())
	Expect(gz.Close()).To(Succeed())
	return buf.Bytes()
}

type trackingBody struct {
	reader     io.Reader
	closeCount atomic.Int32
}

func newTrackingBody(data []byte) *trackingBody {
	return &trackingBody{reader: bytes.NewReader(data)}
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
