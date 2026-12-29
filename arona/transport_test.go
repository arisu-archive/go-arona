package arona_test

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"errors"
	"net/http"

	"github.com/arisu-archive/arona-protos/protos"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/arisu-archive/go-arona/arona"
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

	It("closes the original body once on plain JSON responses and increments RequestCount", func() {
		responseBytes, err := marshalResponseData("Arena_DailyReward", &protos.ArenaDailyRewardResponse{
			ResponsePacket: protos.ResponsePacket{ServerTimeTicks: 250},
		})
		Expect(err).NotTo(HaveOccurred())

		rawBody := newTrackingBody(responseBytes)
		client := arona.NewClient(nil, &http.Client{
			Transport: roundTripperFunc(func(_ *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     make(http.Header),
					Body:       rawBody,
				}, nil
			}),
		}).WithServer(arona.ServerTaiwan)

		session := newTestSession(2001, 5)
		var out protos.ArenaDailyRewardResponse
		_, err = client.Do(newGameRequest(client, session), &out)
		Expect(err).NotTo(HaveOccurred())
		Expect(out.ServerTimeTicks).To(Equal(int64(250)))
		Expect(rawBody.CloseCount()).To(Equal(int32(1)))
		Expect(session.RequestCount).To(Equal(int64(6)))
	})

	It("closes the original body once on gzip responses and decodes payload", func() {
		responseBytes, err := marshalResponseData("Arena_DailyReward", &protos.ArenaDailyRewardResponse{
			ResponsePacket: protos.ResponsePacket{ServerTimeTicks: 500},
		})
		Expect(err).NotTo(HaveOccurred())
		compressed, err := gzipBytes(responseBytes)
		Expect(err).NotTo(HaveOccurred())

		rawBody := newTrackingBody(compressed)
		client := arona.NewClient(nil, &http.Client{
			Transport: roundTripperFunc(func(_ *http.Request) (*http.Response, error) {
				header := make(http.Header)
				header.Set("Content-Encoding", "gzip")
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     header,
					Body:       rawBody,
				}, nil
			}),
		}).WithServer(arona.ServerTaiwan)

		session := newTestSession(2002, 10)
		var out protos.ArenaDailyRewardResponse
		_, err = client.Do(newGameRequest(client, session), &out)
		Expect(err).NotTo(HaveOccurred())
		Expect(out.ServerTimeTicks).To(Equal(int64(500)))
		Expect(rawBody.CloseCount()).To(Equal(int32(1)))
		Expect(session.RequestCount).To(Equal(int64(11)))
	})

	It("closes the original body once and does not increment RequestCount on invalid gzip header", func() {
		rawBody := newTrackingBody([]byte("not-a-gzip-stream"))
		client := arona.NewClient(nil, &http.Client{
			Transport: roundTripperFunc(func(_ *http.Request) (*http.Response, error) {
				header := make(http.Header)
				header.Set("Content-Encoding", "gzip")
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     header,
					Body:       rawBody,
				}, nil
			}),
		}).WithServer(arona.ServerTaiwan)

		session := newTestSession(2003, 7)
		var out protos.ArenaDailyRewardResponse
		_, err := client.Do(newGameRequest(client, session), &out)
		Expect(err).To(HaveOccurred())
		Expect(rawBody.CloseCount()).To(Equal(int32(1)))
		Expect(session.RequestCount).To(Equal(int64(7)))
	})

	It("closes the original body once and still increments RequestCount when plain read fails after valid gzip header", func() {
		responseBytes, err := marshalResponseData("Arena_DailyReward", &protos.ArenaDailyRewardResponse{
			ResponsePacket: protos.ResponsePacket{ServerTimeTicks: 700},
		})
		Expect(err).NotTo(HaveOccurred())
		compressed, err := gzipBytes(responseBytes)
		Expect(err).NotTo(HaveOccurred())

		readErr := errors.New("stream interrupted after gzip header")
		// Provide enough prefix bytes for gzip.NewReader to read the valid 10-byte gzip header,
		// then fail mid-stream during io.ReadAll.
		rawBody := newTrackingReaderBody(&errReader{
			prefix: compressed[:12],
			err:    readErr,
		})
		client := arona.NewClient(nil, &http.Client{
			Transport: roundTripperFunc(func(_ *http.Request) (*http.Response, error) {
				header := make(http.Header)
				header.Set("Content-Encoding", "gzip")
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     header,
					Body:       rawBody,
				}, nil
			}),
		}).WithServer(arona.ServerTaiwan)

		session := newTestSession(2004, 12)
		var out protos.ArenaDailyRewardResponse
		_, err = client.Do(newGameRequest(client, session), &out)
		Expect(errors.Is(err, readErr)).To(BeTrue(), "expected read error, got %v", err)
		Expect(rawBody.CloseCount()).To(Equal(int32(1)))
		Expect(session.RequestCount).To(Equal(int64(13)))
	})

	It("closes the original body once on encrypted responses and increments RequestCount after decrypt", func() {
		aesKey := []byte("0123456789abcdef")
		aesIV := []byte("fedcba9876543210")

		responseBytes, err := marshalResponseData("Arena_DailyReward", &protos.ArenaDailyRewardResponse{
			ResponsePacket: protos.ResponsePacket{ServerTimeTicks: 999},
		})
		Expect(err).NotTo(HaveOccurred())
		encodedBody, err := encryptResponseBody(responseBytes, aesKey, aesIV)
		Expect(err).NotTo(HaveOccurred())

		rawBody := newTrackingBody(encodedBody)
		client := arona.NewClient(nil, &http.Client{
			Transport: roundTripperFunc(func(_ *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     make(http.Header),
					Body:       rawBody,
				}, nil
			}),
		}).WithServer(arona.ServerTaiwan)

		session := newTestSession(2005, 20)
		session.ClientKeyBundle = arona.AESKeyBundle{Key: aesKey, IV: aesIV}
		session.ServerKeyBundle = arona.AESKeyBundle{Key: []byte("server-key"), IV: []byte("server-iv")}

		var out protos.ArenaDailyRewardResponse
		_, err = client.Do(newGameRequest(client, session), &out)
		Expect(err).NotTo(HaveOccurred())
		Expect(out.ServerTimeTicks).To(Equal(int64(999)))
		Expect(rawBody.CloseCount()).To(Equal(int32(1)))
		Expect(session.RequestCount).To(Equal(int64(21)))
	})

	It("closes the original body once on gzip-compressed encrypted responses", func() {
		aesKey := []byte("0123456789abcdef")
		aesIV := []byte("fedcba9876543210")

		responseBytes, err := marshalResponseData("Arena_DailyReward", &protos.ArenaDailyRewardResponse{
			ResponsePacket: protos.ResponsePacket{ServerTimeTicks: 1234},
		})
		Expect(err).NotTo(HaveOccurred())
		encodedBody, err := encryptResponseBody(responseBytes, aesKey, aesIV)
		Expect(err).NotTo(HaveOccurred())
		compressed, err := gzipBytes(encodedBody)
		Expect(err).NotTo(HaveOccurred())

		rawBody := newTrackingBody(compressed)
		client := arona.NewClient(nil, &http.Client{
			Transport: roundTripperFunc(func(_ *http.Request) (*http.Response, error) {
				header := make(http.Header)
				header.Set("Content-Encoding", "gzip")
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     header,
					Body:       rawBody,
				}, nil
			}),
		}).WithServer(arona.ServerTaiwan)

		session := newTestSession(2008, 50)
		session.ClientKeyBundle = arona.AESKeyBundle{Key: aesKey, IV: aesIV}
		session.ServerKeyBundle = arona.AESKeyBundle{Key: []byte("server-key"), IV: []byte("server-iv")}

		var out protos.ArenaDailyRewardResponse
		_, err = client.Do(newGameRequest(client, session), &out)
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
					return newTrackingReaderBody(&errReader{err: readErr})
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
			client := arona.NewClient(nil, &http.Client{
				Transport: roundTripperFunc(func(_ *http.Request) (*http.Response, error) {
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     make(http.Header),
						Body:       rawBody,
					}, nil
				}),
			}).WithServer(arona.ServerTaiwan)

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
		responseBytes, err := marshalResponseData("Error", &protos.ErrorPacket{
			ErrorCode: protos.WebAPIErrorCode_InvalidSession,
			Reason:    "session expired",
		})
		Expect(err).NotTo(HaveOccurred())
		compressed, err := gzipBytes(responseBytes)
		Expect(err).NotTo(HaveOccurred())

		rawBody := newTrackingBody(compressed)
		client := arona.NewClient(nil, &http.Client{
			Transport: roundTripperFunc(func(_ *http.Request) (*http.Response, error) {
				header := make(http.Header)
				header.Set("Content-Encoding", "gzip")
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     header,
					Body:       rawBody,
				}, nil
			}),
		}).WithServer(arona.ServerTaiwan)

		session := newTestSession(2007, 40)
		var out protos.ArenaDailyRewardResponse
		_, err = client.Do(newGameRequest(client, session), &out)
		Expect(err).To(HaveOccurred())

		var invalidSessionErr *arona.InvalidSessionError
		Expect(errors.As(err, &invalidSessionErr)).To(BeTrue(), "expected InvalidSessionError, got %v", err)
		Expect(invalidSessionErr.Code()).To(Equal(protos.WebAPIErrorCode_InvalidSession))
		Expect(rawBody.CloseCount()).To(Equal(int32(1)))
		Expect(session.RequestCount).To(Equal(int64(41)))
	})

	It("closes the original body once and increments RequestCount on plain read failure", func() {
		readErr := errors.New("plain body read failed")
		rawBody := newTrackingReaderBody(&errReader{err: readErr})
		client := arona.NewClient(nil, &http.Client{
			Transport: roundTripperFunc(func(_ *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     make(http.Header),
					Body:       rawBody,
				}, nil
			}),
		}).WithServer(arona.ServerTaiwan)

		session := newTestSession(2009, 60)
		var out protos.ArenaDailyRewardResponse
		_, err := client.Do(newGameRequest(client, session), &out)
		Expect(errors.Is(err, readErr)).To(BeTrue(), "expected read error, got %v", err)
		Expect(rawBody.CloseCount()).To(Equal(int32(1)))
		Expect(session.RequestCount).To(Equal(int64(61)))
	})

	It("returns ErrWebAPIError without InvalidSessionError for non-session API errors and closes raw body once", func() {
		responseBytes, err := marshalResponseData("Error", &protos.ErrorPacket{
			ErrorCode: protos.WebAPIErrorCode_InternalServerError,
			Reason:    "internal failure",
		})
		Expect(err).NotTo(HaveOccurred())

		rawBody := newTrackingBody(responseBytes)
		client := arona.NewClient(nil, &http.Client{
			Transport: roundTripperFunc(func(_ *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     make(http.Header),
					Body:       rawBody,
				}, nil
			}),
		}).WithServer(arona.ServerTaiwan)

		session := newTestSession(2010, 70)
		var out protos.ArenaDailyRewardResponse
		_, err = client.Do(newGameRequest(client, session), &out)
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
			client := arona.NewClient(nil, &http.Client{
				Transport: roundTripperFunc(func(_ *http.Request) (*http.Response, error) {
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     make(http.Header),
						Body:       rawBody,
					}, nil
				}),
			}).WithServer(arona.ServerTaiwan)

			session := newTestSession(2011, 80)
			var out protos.ArenaDailyRewardResponse
			_, err := client.Do(newGameRequest(client, session), &out)
			Expect(err).To(HaveOccurred(), "case %s should fail", tc.name)
			Expect(rawBody.CloseCount()).To(Equal(int32(1)), "case %s should close raw body once", tc.name)
			Expect(session.RequestCount).To(Equal(int64(81)), "case %s should increment RequestCount", tc.name)
		}
	})

	It("keeps the original body closed once even when the caller also closes Response.Body", func() {
		responseBytes, err := marshalResponseData("Arena_DailyReward", &protos.ArenaDailyRewardResponse{
			ResponsePacket: protos.ResponsePacket{ServerTimeTicks: 321},
		})
		Expect(err).NotTo(HaveOccurred())

		rawBody := newTrackingBody(responseBytes)
		client := arona.NewClient(nil, &http.Client{
			Transport: roundTripperFunc(func(_ *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     make(http.Header),
					Body:       rawBody,
				}, nil
			}),
		}).WithServer(arona.ServerTaiwan)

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
