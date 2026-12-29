package arona_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"sync"
	"sync/atomic"

	"github.com/arisu-archive/arona-protos/protos"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/arisu-archive/go-arona/v2/arona"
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

func marshalResponseData(protocol string, packet any) []byte {
	GinkgoHelper()

	packetBytes, err := json.Marshal(packet)
	Expect(err).NotTo(HaveOccurred())

	data, err := json.Marshal(arona.ResponseData{
		Protocol: protocol,
		Packet:   string(packetBytes),
	})
	Expect(err).NotTo(HaveOccurred())
	return data
}

func okJSONResponse(protocol string, packet any) *http.Response {
	GinkgoHelper()

	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     make(http.Header),
		Body:       io.NopCloser(bytes.NewReader(marshalResponseData(protocol, packet))),
	}
}

type recordingJSONSerializer struct {
	arona.DefaultJSONSerializer
	mu               sync.Mutex
	serialized       [][]byte
	serializeCalls   atomic.Int32
	deserializeCalls atomic.Int32
	serializeErr     error
}

func (s *recordingJSONSerializer) Serialize(v any, indent string) ([]byte, error) {
	s.serializeCalls.Add(1)
	if s.serializeErr != nil {
		return nil, s.serializeErr
	}
	data, err := s.DefaultJSONSerializer.Serialize(v, indent)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.serialized = append(s.serialized, bytes.Clone(data))
	s.mu.Unlock()
	return data, nil
}

func (s *recordingJSONSerializer) Deserialize(data []byte, v any) error {
	s.deserializeCalls.Add(1)
	return s.DefaultJSONSerializer.Deserialize(data, v)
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
