package arona_test

import (
	"context"
	"crypto/rsa"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"net/http"

	"github.com/arisu-archive/arona-protos/protos"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	encoder "github.com/arisu-archive/protocol-encoder-go/v2/pkg/encoder/arona"

	"github.com/arisu-archive/go-arona/v2/arona"
)

var _ = Describe("Client configuration", func() {
	It("applies JSONSerializer changes made after WithServer to both requests and responses", func() {
		transportCalls := 0
		httpClient := &http.Client{
			Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
				defer req.Body.Close()
				transportCalls++
				return okJSONResponse("Arena_DailyReward", &protos.ArenaDailyRewardResponse{
					ResponsePacket: protos.ResponsePacket{ServerTimeTicks: 4242},
				}), nil
			}),
		}

		beforeSerializer := &recordingJSONSerializer{}
		base := arona.NewClient(nil, httpClient)
		base.JSONSerializer = beforeSerializer

		client := base.WithServer(arona.ServerTaiwan)
		afterSerializer := &recordingJSONSerializer{}
		client.JSONSerializer = afterSerializer

		session := newTestSession(1001, 1)
		req, err := client.R().WithSession(session).Game(
			context.Background(),
			protos.Protocol_Arena_DailyReward,
			arona.ArenaDailyRewardRequestWrapper{
				ArenaDailyRewardRequest: &protos.ArenaDailyRewardRequest{},
			},
		)
		Expect(err).NotTo(HaveOccurred())

		var resp protos.ArenaDailyRewardResponse
		_, err = client.Do(req, &resp)
		Expect(err).NotTo(HaveOccurred())
		Expect(transportCalls).To(Equal(1))
		Expect(afterSerializer.serialized).To(HaveLen(1))

		var sent protos.ArenaDailyRewardRequest
		Expect(json.Unmarshal(afterSerializer.serialized[0], &sent)).To(Succeed())
		Expect(sent.Protocol).To(Equal(protos.Protocol_Arena_DailyReward))
		Expect(resp.ServerTimeTicks).To(Equal(int64(4242)))
		Expect(beforeSerializer.serializeCalls.Load()).To(Equal(int32(0)))
		Expect(beforeSerializer.deserializeCalls.Load()).To(Equal(int32(0)))
		Expect(afterSerializer.serializeCalls.Load()).To(Equal(int32(1)))
		Expect(afterSerializer.deserializeCalls.Load()).To(Equal(int32(2)))
	})

	It("encodes the outer protocol and applies XorEncryptionKey changes made after WithServer", func() {
		const customXorKey byte = 0x5A
		var mxPacket []byte
		httpClient := &http.Client{
			Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
				defer req.Body.Close()

				file, _, err := req.FormFile("mx")
				Expect(err).NotTo(HaveOccurred())
				mxPacket, err = io.ReadAll(file)
				Expect(err).NotTo(HaveOccurred())
				Expect(file.Close()).To(Succeed())

				return okJSONResponse("Arena_DailyReward", &protos.ArenaDailyRewardResponse{}), nil
			}),
		}

		client := arona.NewClient(nil, httpClient).WithServer(arona.ServerTaiwan)
		client.XorEncryptionKey = customXorKey

		const initialRequestCount int64 = 1
		session := newTestSession(1002, initialRequestCount)
		_, err := client.Arena.DailyReward(context.Background(), session)
		Expect(err).NotTo(HaveOccurred())

		Expect(len(mxPacket)).To(BeNumerically(">=", 10))
		checksum := binary.LittleEndian.Uint32(mxPacket[:4])

		expectedReq := &protos.ArenaDailyRewardRequest{}
		expectedReq.Protocol = protos.Protocol_Arena_DailyReward
		expectedReq.SessionKey = session.SessionKey
		expectedReq.AccountId = session.AccountServerId
		expectedReq.Hash = initialRequestCount | (int64(protos.Protocol_Arena_DailyReward) << 32)

		expectedProcessor := &arona.Processor{
			XorKey:         customXorKey,
			JSONSerializer: &arona.DefaultJSONSerializer{},
		}
		expectedPayload, err := expectedProcessor.Process(
			arona.ArenaDailyRewardRequestWrapper{ArenaDailyRewardRequest: expectedReq},
			session,
			false,
		)
		Expect(err).NotTo(HaveOccurred())

		expectedPacket := expectedProcessor.BuildPacket(
			expectedPayload,
			checksum,
			encoder.Encode(protos.Protocol_Arena_DailyReward, checksum),
			session,
		)
		Expect(mxPacket).To(Equal(expectedPacket))
	})

	It("preserves custom configuration and isolates original client across WithServer", func() {
		var seenHosts []string
		var seenAgents []string
		httpClient := &http.Client{
			Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
				defer req.Body.Close()
				seenHosts = append(seenHosts, req.URL.Host)
				seenAgents = append(seenAgents, req.Header.Get("User-Agent"))
				return okJSONResponse("Arena_DailyReward", &protos.ArenaDailyRewardResponse{}), nil
			}),
		}

		base := arona.NewClient(nil, httpClient)
		base.UserAgent = "CustomAgent/1.0"
		base.XorEncryptionKey = 0x42
		serializer := &recordingJSONSerializer{}
		base.JSONSerializer = serializer

		tw := base.WithServer(arona.ServerTaiwan)
		asia := tw.WithServer(arona.ServerAsia)
		asia.XorEncryptionKey = 0x7F

		Expect(base.GameURL).To(BeNil())
		Expect(tw.GameURL.Host).To(ContainSubstring("tw"))
		Expect(asia.GameURL.Host).To(ContainSubstring("th"))
		Expect(tw.XorEncryptionKey).To(Equal(byte(0x42)))
		Expect(asia.XorEncryptionKey).To(Equal(byte(0x7F)))

		_, err := tw.Arena.DailyReward(context.Background(), newTestSession(1003, 1))
		Expect(err).NotTo(HaveOccurred())
		_, err = asia.Arena.DailyReward(context.Background(), newTestSession(1003, 2))
		Expect(err).NotTo(HaveOccurred())

		Expect(seenHosts).To(Equal([]string{tw.GameURL.Host, asia.GameURL.Host}))
		Expect(seenAgents).To(Equal([]string{"CustomAgent/1.0", "CustomAgent/1.0"}))
		Expect(serializer.serializeCalls.Load()).To(Equal(int32(2)))
	})

	It("registers a distinct Cafe service per client and routes each through its own server", func() {
		var seenHosts []string
		httpClient := &http.Client{
			Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
				defer req.Body.Close()
				seenHosts = append(seenHosts, req.URL.Host)
				return okJSONResponse("Cafe_Get", &protos.CafeGetInfoResponse{
					CafeDBs: []*protos.CafeDB{
						{CafeDBId: 11, CafeRank: 8},
					},
				}), nil
			}),
		}

		tw := arona.NewClient(nil, httpClient).WithServer(arona.ServerTaiwan)
		asia := tw.WithServer(arona.ServerAsia)

		Expect(tw.Cafe).NotTo(BeNil())
		Expect(asia.Cafe).NotTo(BeNil())
		Expect(asia.Cafe).NotTo(BeIdenticalTo(tw.Cafe))

		twResp, err := tw.Cafe.GetInfo(context.Background(), newTestSession(1004, 1))
		Expect(err).NotTo(HaveOccurred())
		Expect(twResp.CafeDBs).To(HaveLen(1))
		Expect(twResp.CafeDBs[0].CafeDBId).To(Equal(int64(11)))

		asiaResp, err := asia.Cafe.GetInfo(context.Background(), newTestSession(1004, 2))
		Expect(err).NotTo(HaveOccurred())
		Expect(asiaResp.CafeDBs).To(HaveLen(1))

		Expect(seenHosts).To(Equal([]string{tw.GameURL.Host, asia.GameURL.Host}))
	})

	It("preserves injected http.Client behavior and isolates caller mutations across WithServer", func() {
		redirectBlocked := errors.New("redirect policy invoked")
		redirectCalls := 0
		transportCalls := 0

		injected := &http.Client{
			Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
				defer req.Body.Close()
				transportCalls++
				header := make(http.Header)
				header.Set("Location", "https://example.invalid/redirected")
				return &http.Response{
					StatusCode: http.StatusFound,
					Header:     header,
					Body:       http.NoBody,
				}, nil
			}),
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
				redirectCalls++
				return redirectBlocked
			},
		}

		base := arona.NewClient(nil, injected)
		// Mutating the caller's http.Client after NewClient must not affect the client or clones.
		injected.Transport = roundTripperFunc(func(_ *http.Request) (*http.Response, error) {
			return nil, errors.New("mutated caller transport should not be used")
		})
		injected.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
			return errors.New("mutated caller CheckRedirect should not be used")
		}

		tw := base.WithServer(arona.ServerTaiwan)
		asia := tw.WithServer(arona.ServerAsia)

		_, err := asia.Arena.DailyReward(context.Background(), newTestSession(1005, 1))
		Expect(errors.Is(err, redirectBlocked)).To(BeTrue(), "expected original CheckRedirect error, got %v", err)
		Expect(transportCalls).To(Equal(1))
		Expect(redirectCalls).To(Equal(1))
	})

	It("preserves default headers, custom header precedence, session option order, and API routing", func() {
		pubKey := &rsa.PublicKey{
			N: new(big.Int).Lsh(big.NewInt(1), 2047),
			E: 65537,
		}
		serializer := &recordingJSONSerializer{}
		client := arona.NewClient(pubKey, nil).WithServer(arona.ServerTaiwan)
		client.UserAgent = "DefaultAgent/2.0"
		client.JSONSerializer = serializer

		// Gateway request without session keeps caller's WithHash(0) and targets GatewayURL.
		gatewayReq, err := client.R().
			WithGatewayBypass().
			Gateway(
				context.Background(),
				protos.Protocol_Queuing_GetTicket,
				arona.QueuingGetTicketRequestWrapper{
					QueuingGetTicketRequest: &protos.QueuingGetTicketRequest{},
				},
				arona.WithHash(0),
			)
		Expect(err).NotTo(HaveOccurred())
		Expect(gatewayReq.URL.Host).To(Equal(client.GatewayURL.Host))
		Expect(gatewayReq.URL.Path).To(Equal("/api/gateway"))
		Expect(gatewayReq.Header.Get("User-Agent")).To(Equal("DefaultAgent/2.0"))
		Expect(gatewayReq.Header.Get("Mx")).To(Equal("2"))
		Expect(gatewayReq.Header.Get("Ks")).To(Equal("2048"))
		Expect(gatewayReq.Header.Get("Accept-Encoding")).To(Equal("identity"))

		Expect(serializer.serialized).To(HaveLen(1))
		var gatewaySent protos.QueuingGetTicketRequest
		Expect(json.Unmarshal(serializer.serialized[0], &gatewaySent)).To(Succeed())
		Expect(gatewaySent.Hash).To(Equal(int64(0)))

		// Game request with session applies withSessionKey after caller opts without aliasing caller slice,
		// targets GameURL, and lets custom headers override defaults.
		session := newTestSession(1006, 9)
		sentinelOptCalled := false
		backing := make([]arona.PacketPopulatorOption, 2, 4)
		backing[0] = arona.WithRequestCount(999)
		backing[1] = func(_ *protos.RequestPacket) { sentinelOptCalled = true }
		callerOpts := backing[:1]

		gameReq, err := client.R().
			WithSession(session).
			WithGatewayBypass().
			WithHeader("User-Agent", "OverrideAgent/3.0").
			WithHeaders(map[string]string{
				"Accept-Encoding": "gzip",
				"X-Custom":        "custom-value",
			}).
			Game(
				context.Background(),
				protos.Protocol_Arena_DailyReward,
				arona.ArenaDailyRewardRequestWrapper{
					ArenaDailyRewardRequest: &protos.ArenaDailyRewardRequest{},
				},
				callerOpts...,
			)
		Expect(err).NotTo(HaveOccurred())
		Expect(gameReq.URL.Host).To(Equal(client.GameURL.Host))
		Expect(gameReq.URL.Path).To(Equal("/api/gateway"))
		Expect(gameReq.Header.Get("User-Agent")).To(Equal("OverrideAgent/3.0"))
		Expect(gameReq.Header.Get("Accept-Encoding")).To(Equal("gzip"))
		Expect(gameReq.Header.Get("X-Custom")).To(Equal("custom-value"))

		Expect(serializer.serialized).To(HaveLen(2))
		var gameSent protos.ArenaDailyRewardRequest
		Expect(json.Unmarshal(serializer.serialized[1], &gameSent)).To(Succeed())
		expectedHash := int64(9) | (int64(protos.Protocol_Arena_DailyReward) << 32)
		Expect(gameSent.Hash).To(Equal(expectedHash))
		Expect(gameSent.AccountId).To(Equal(int64(1006)))

		// Caller's spare capacity slot in backing array must remain intact.
		backing[1](&protos.RequestPacket{})
		Expect(sentinelOptCalled).To(BeTrue())
	})
})
