package arona_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
	"github.com/arisu-archive/arona-protos/protos"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	encoder "github.com/arisu-archive/protocol-encoder-go/v2/pkg/encoder/arona"

	"github.com/arisu-archive/go-arona/arona"
)

type failingJSONSerializer struct {
	base         arona.DefaultJSONSerializer
	serializeErr error
}

func (s *failingJSONSerializer) Serialize(v any, indent string) ([]byte, error) {
	if s.serializeErr != nil {
		return nil, s.serializeErr
	}
	return s.base.Serialize(v, indent)
}

func (s *failingJSONSerializer) Deserialize(data []byte, v any) error {
	return s.base.Deserialize(data, v)
}

func (s *failingJSONSerializer) DeserializeReader(r io.Reader, v any) error {
	return s.base.DeserializeReader(r, v)
}

var _ = Describe("Service regressions", func() {
	Describe("Shop.BuyMerchandise", func() {
		It("sends Shop_BuyMerchandise (10000) once with merchandise fields and decodes the response", func() {
			var captured []capturedRequest
			httpClient := &http.Client{
				Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
					decoded, err := decodeMultipartRequest(req, 0xD9)
					Expect(err).NotTo(HaveOccurred())
					captured = append(captured, decoded)

					responseBytes, err := marshalResponseData("Shop_BuyMerchandise", &protos.ShopBuyMerchandiseResponse{
						ShopProductDB: &protos.ShopProductDB{
							EventContentId: 901,
							ShopExcelId:    42,
							PurchaseCount:  3,
						},
					})
					Expect(err).NotTo(HaveOccurred())
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     make(http.Header),
						Body:       newTrackingBody(responseBytes),
					}, nil
				}),
			}

			client := arona.NewClient(nil, httpClient).WithServer(arona.ServerTaiwan)
			resp, err := client.Shop.BuyMerchandise(
				context.Background(),
				newTestSession(3001, 1),
				arona.ShopMerchandise{
					IsRefreshGoods: true,
					ShopUniqueID:   42,
					GoodsID:        777,
					PurchaseCount:  3,
				},
			)
			Expect(err).NotTo(HaveOccurred())
			Expect(captured).To(HaveLen(1))

			wire := captured[0]
			Expect(wire.EncodedProtocol).To(Equal(encoder.Encode(protos.Protocol_Shop_BuyMerchandise, wire.Checksum)))
			Expect(wire.EncodedProtocol).NotTo(Equal(encoder.Encode(protos.Protocol_Cafe_SummonCharacterTicketUse, wire.Checksum)))

			var sent protos.ShopBuyMerchandiseRequest
			Expect(json.Unmarshal(wire.PayloadJSON, &sent)).To(Succeed())
			Expect(sent.Protocol).To(Equal(protos.Protocol_Shop_BuyMerchandise))
			Expect(sent.IsRefreshGoods).To(BeTrue())
			Expect(sent.ShopUniqueId).To(Equal(int64(42)))
			Expect(sent.GoodsId).To(Equal(int64(777)))
			Expect(sent.PurchaseCount).To(Equal(int64(3)))

			Expect(resp).NotTo(BeNil())
			Expect(resp.ShopProductDB).NotTo(BeNil())
			Expect(resp.ShopProductDB.EventContentId).To(Equal(int64(901)))
			Expect(resp.ShopProductDB.ShopExcelId).To(Equal(int64(42)))
			Expect(resp.ShopProductDB.PurchaseCount).To(Equal(int64(3)))
		})

		It("keeps Cafe.SummonByTicket on Cafe_SummonCharacterTicketUse (20020) as a control", func() {
			var captured []capturedRequest
			httpClient := &http.Client{
				Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
					decoded, err := decodeMultipartRequest(req, 0xD9)
					Expect(err).NotTo(HaveOccurred())
					captured = append(captured, decoded)

					responseBytes, err := marshalResponseData("Cafe_SummonCharacterTicketUse", &protos.CafeSummonCharacterTicketUseResponse{
						CafeDB: &protos.CafeDB{
							CafeDBId: 55,
							CafeRank: 9,
						},
					})
					Expect(err).NotTo(HaveOccurred())
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     make(http.Header),
						Body:       newTrackingBody(responseBytes),
					}, nil
				}),
			}

			client := arona.NewClient(nil, httpClient).WithServer(arona.ServerTaiwan)
			resp, err := client.Cafe.SummonByTicket(context.Background(), newTestSession(3005, 1), 55, 888)
			Expect(err).NotTo(HaveOccurred())
			Expect(captured).To(HaveLen(1))

			wire := captured[0]
			Expect(wire.EncodedProtocol).To(Equal(encoder.Encode(protos.Protocol_Cafe_SummonCharacterTicketUse, wire.Checksum)))
			Expect(wire.EncodedProtocol).NotTo(Equal(encoder.Encode(protos.Protocol_Shop_BuyMerchandise, wire.Checksum)))

			var sent protos.CafeSummonCharacterTicketUseRequest
			Expect(json.Unmarshal(wire.PayloadJSON, &sent)).To(Succeed())
			Expect(sent.Protocol).To(Equal(protos.Protocol_Cafe_SummonCharacterTicketUse))
			Expect(sent.CafeDBId).To(Equal(int64(55)))
			Expect(sent.CharacterServerId).To(Equal(int64(888)))

			Expect(resp).NotTo(BeNil())
			Expect(resp.CafeDB).NotTo(BeNil())
			Expect(resp.CafeDB.CafeDBId).To(Equal(int64(55)))
			Expect(resp.CafeDB.CafeRank).To(Equal(int32(9)))
		})
	})

	Describe("EliminateRaid opponent search", func() {
		It("applies Search options in order after WithBossGroup before serialization and isolates builder reuse", func() {
			var captured []capturedRequest
			httpClient := &http.Client{
				Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
					decoded, err := decodeMultipartRequest(req, 0xD9)
					Expect(err).NotTo(HaveOccurred())
					captured = append(captured, decoded)

					responseBytes, err := marshalResponseData("EliminateRaid_OpponentList", &protos.EliminateRaidOpponentListResponse{})
					Expect(err).NotTo(HaveOccurred())
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     make(http.Header),
						Body:       newTrackingBody(responseBytes),
					}, nil
				}),
			}

			client := arona.NewClient(nil, httpClient).WithServer(arona.ServerTaiwan)
			session := newTestSession(3002, 1)

			base := client.EliminateRaid.WithOpponentRank(15)
			withGroup := base.WithBossGroup(1)

			var observedGroups []int32
			opt1Calls := 0
			opt2Calls := 0

			_, err := withGroup.Search(
				context.Background(),
				session,
				func(r *protos.EliminateRaidOpponentListRequest) {
					opt1Calls++
					Expect(r.BossGroupIndex).NotTo(BeNil())
					observedGroups = append(observedGroups, *r.BossGroupIndex)
					*r.BossGroupIndex = 2
					*r.Rank = 25
					r.IsUpper = true
				},
				func(r *protos.EliminateRaidOpponentListRequest) {
					opt2Calls++
					Expect(r.BossGroupIndex).NotTo(BeNil())
					observedGroups = append(observedGroups, *r.BossGroupIndex)
					r.BossGroupIndex = int32Ptr(3)
					r.IsFirstRequest = true
				},
			)
			Expect(err).NotTo(HaveOccurred())
			Expect(opt1Calls).To(Equal(1))
			Expect(opt2Calls).To(Equal(1))
			Expect(observedGroups).To(Equal([]int32{1, 2}))

			// Reuse withGroup without temporary options: must retain Rank=15, BossGroupIndex=1, IsUpper=false, IsFirstRequest=false.
			_, err = withGroup.Search(context.Background(), session)
			Expect(err).NotTo(HaveOccurred())

			// Calling WithBossGroup separately on a builder still configures BossGroupIndex on that builder.
			separate := client.EliminateRaid.WithOpponentRank(120)
			separate.WithBossGroup(7)
			_, err = separate.Search(context.Background(), session)
			Expect(err).NotTo(HaveOccurred())

			// Chaining WithBossGroup also configures BossGroupIndex.
			_, err = client.EliminateRaid.WithOpponentRank(120).WithBossGroup(7).Search(context.Background(), session)
			Expect(err).NotTo(HaveOccurred())

			Expect(captured).To(HaveLen(4))

			var first, second, third, fourth protos.EliminateRaidOpponentListRequest
			Expect(json.Unmarshal(captured[0].PayloadJSON, &first)).To(Succeed())
			Expect(json.Unmarshal(captured[1].PayloadJSON, &second)).To(Succeed())
			Expect(json.Unmarshal(captured[2].PayloadJSON, &third)).To(Succeed())
			Expect(json.Unmarshal(captured[3].PayloadJSON, &fourth)).To(Succeed())

			Expect(first.Protocol).To(Equal(protos.Protocol_EliminateRaid_OpponentList))
			Expect(first.SearchType).To(Equal(flatdata.RankingSearchTypeRank))
			Expect(first.Rank).To(Equal(int64Ptr(25)))
			Expect(first.BossGroupIndex).To(Equal(int32Ptr(3)))
			Expect(first.IsUpper).To(BeTrue())
			Expect(first.IsFirstRequest).To(BeTrue())

			Expect(second.SearchType).To(Equal(flatdata.RankingSearchTypeRank))
			Expect(second.Rank).To(Equal(int64Ptr(15)))
			Expect(second.BossGroupIndex).To(Equal(int32Ptr(1)))
			Expect(second.IsUpper).To(BeFalse())
			Expect(second.IsFirstRequest).To(BeFalse())

			Expect(third.SearchType).To(Equal(flatdata.RankingSearchTypeRank))
			Expect(third.Rank).To(Equal(int64Ptr(120)))
			Expect(third.BossGroupIndex).To(Equal(int32Ptr(7)))
			Expect(third.IsUpper).To(BeFalse())
			Expect(third.IsFirstRequest).To(BeFalse())

			Expect(fourth.SearchType).To(Equal(flatdata.RankingSearchTypeRank))
			Expect(fourth.Rank).To(Equal(int64Ptr(120)))
			Expect(fourth.BossGroupIndex).To(Equal(int32Ptr(7)))
			Expect(fourth.IsUpper).To(BeFalse())
			Expect(fourth.IsFirstRequest).To(BeFalse())
		})

		It("fails before transport when a nil option is supplied to Search", func() {
			transportCalls := 0
			transportErr := errors.New("unexpected transport call")
			httpClient := &http.Client{
				Transport: roundTripperFunc(func(_ *http.Request) (*http.Response, error) {
					transportCalls++
					return nil, transportErr
				}),
			}

			client := arona.NewClient(nil, httpClient).WithServer(arona.ServerTaiwan)
			builder := client.EliminateRaid.WithOpponentRank(15)

			Expect(func() {
				_, _ = builder.Search(context.Background(), newTestSession(3006, 1), nil)
			}).To(Panic())
			Expect(transportCalls).To(Equal(0))
		})

		It("isolates Score pointer mutations when reusing WithOpponentScore builder", func() {
			var captured []capturedRequest
			httpClient := &http.Client{
				Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
					decoded, err := decodeMultipartRequest(req, 0xD9)
					Expect(err).NotTo(HaveOccurred())
					captured = append(captured, decoded)

					responseBytes, err := marshalResponseData("EliminateRaid_OpponentList", &protos.EliminateRaidOpponentListResponse{})
					Expect(err).NotTo(HaveOccurred())
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     make(http.Header),
						Body:       newTrackingBody(responseBytes),
					}, nil
				}),
			}

			client := arona.NewClient(nil, httpClient).WithServer(arona.ServerTaiwan)
			session := newTestSession(3003, 1)
			builder := client.EliminateRaid.WithOpponentScore(1000)

			_, err := builder.Search(context.Background(), session, func(r *protos.EliminateRaidOpponentListRequest) {
				Expect(r.Score).NotTo(BeNil())
				*r.Score = 2500
			})
			Expect(err).NotTo(HaveOccurred())

			_, err = builder.Search(context.Background(), session)
			Expect(err).NotTo(HaveOccurred())

			Expect(captured).To(HaveLen(2))
			var first, second protos.EliminateRaidOpponentListRequest
			Expect(json.Unmarshal(captured[0].PayloadJSON, &first)).To(Succeed())
			Expect(json.Unmarshal(captured[1].PayloadJSON, &second)).To(Succeed())

			Expect(first.SearchType).To(Equal(flatdata.RankingSearchTypeScore))
			Expect(first.Score).To(Equal(int64Ptr(2500)))
			Expect(second.SearchType).To(Equal(flatdata.RankingSearchTypeScore))
			Expect(second.Score).To(Equal(int64Ptr(1000)))
		})

		It("applies options before serialization and populates the passed payload on direct GetOpponents", func() {
			var captured []capturedRequest
			httpClient := &http.Client{
				Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
					decoded, err := decodeMultipartRequest(req, 0xD9)
					Expect(err).NotTo(HaveOccurred())
					captured = append(captured, decoded)

					responseBytes, err := marshalResponseData("EliminateRaid_OpponentList", &protos.EliminateRaidOpponentListResponse{})
					Expect(err).NotTo(HaveOccurred())
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     make(http.Header),
						Body:       newTrackingBody(responseBytes),
					}, nil
				}),
			}

			client := arona.NewClient(nil, httpClient).WithServer(arona.ServerTaiwan)
			payload := arona.EliminateRaidOpponentListRequestWrapper{
				EliminateRaidOpponentListRequest: &protos.EliminateRaidOpponentListRequest{
					SearchType: flatdata.RankingSearchTypeRank,
					Rank:       int64Ptr(50),
				},
			}

			_, err := client.EliminateRaid.GetOpponents(
				context.Background(),
				newTestSession(3004, 1),
				payload,
				func(r *protos.EliminateRaidOpponentListRequest) {
					r.BossGroupIndex = int32Ptr(2)
					r.IsUpper = true
				},
			)
			Expect(err).NotTo(HaveOccurred())
			Expect(captured).To(HaveLen(1))

			// Verify wire bytes captured at serialization time have the option mutations.
			var sent protos.EliminateRaidOpponentListRequest
			Expect(json.Unmarshal(captured[0].PayloadJSON, &sent)).To(Succeed())
			Expect(sent.Rank).To(Equal(int64Ptr(50)))
			Expect(sent.BossGroupIndex).To(Equal(int32Ptr(2)))
			Expect(sent.IsUpper).To(BeTrue())

			// Direct GetOpponents retains populating the passed payload object.
			Expect(payload.BossGroupIndex).To(Equal(int32Ptr(2)))
			Expect(payload.IsUpper).To(BeTrue())
		})
	})
})

var _ = Describe("Game service operations", func() {
	type operationCase struct {
		name           string
		wantProtocol   protos.Protocol
		responsePacket any
		call           func(ctx context.Context, client *arona.Client, session *arona.UserSession) error
		assertRequest  func(payloadJSON []byte, session *arona.UserSession)
	}

	type ctxKey struct{}
	const initialRequestCount int64 = 10

	assertEnvelope := func(pkt protos.RequestPacket, wantProtocol protos.Protocol, session *arona.UserSession) {
		Expect(pkt.Protocol).To(Equal(wantProtocol))
		Expect(pkt.AccountId).To(Equal(session.AccountServerId))
		Expect(pkt.SessionKey).NotTo(BeNil())
		Expect(pkt.SessionKey.MxToken).To(Equal(session.MxToken))
		Expect(pkt.Hash).To(Equal(initialRequestCount | (int64(wantProtocol) << 32)))
	}

	cases := []operationCase{
		// Arena (3)
		{
			name:         "Arena.GetRanks",
			wantProtocol: protos.Protocol_Arena_RankList,
			responsePacket: &protos.ArenaRankListResponse{
				TopRankedUserDBs: []*protos.ArenaUserDB{
					{AccountServerId: 501, NickName: "Alice", Rank: 11},
				},
			},
			call: func(ctx context.Context, client *arona.Client, session *arona.UserSession) error {
				resp, err := client.Arena.GetRanks(ctx, session, 11, 25)
				if err != nil {
					return err
				}
				Expect(resp.TopRankedUserDBs).To(HaveLen(1))
				Expect(resp.TopRankedUserDBs[0].AccountServerId).To(Equal(int64(501)))
				Expect(resp.TopRankedUserDBs[0].NickName).To(Equal("Alice"))
				Expect(resp.TopRankedUserDBs[0].Rank).To(Equal(int64(11)))
				return nil
			},
			assertRequest: func(payloadJSON []byte, session *arona.UserSession) {
				var req protos.ArenaRankListRequest
				Expect(json.Unmarshal(payloadJSON, &req)).To(Succeed())
				assertEnvelope(req.RequestPacket, protos.Protocol_Arena_RankList, session)
				Expect(req.StartIndex).To(Equal(int32(11)))
				Expect(req.Count).To(Equal(int32(25)))
			},
		},
		{
			name:         "Arena.DailyReward",
			wantProtocol: protos.Protocol_Arena_DailyReward,
			responsePacket: &protos.ArenaDailyRewardResponse{
				ResponsePacket: protos.ResponsePacket{ServerTimeTicks: 1001},
			},
			call: func(ctx context.Context, client *arona.Client, session *arona.UserSession) error {
				resp, err := client.Arena.DailyReward(ctx, session)
				if err != nil {
					return err
				}
				Expect(resp.ServerTimeTicks).To(Equal(int64(1001)))
				return nil
			},
			assertRequest: func(payloadJSON []byte, session *arona.UserSession) {
				var req protos.ArenaDailyRewardRequest
				Expect(json.Unmarshal(payloadJSON, &req)).To(Succeed())
				assertEnvelope(req.RequestPacket, protos.Protocol_Arena_DailyReward, session)
			},
		},
		{
			name:         "Arena.CumulativeTimeReward",
			wantProtocol: protos.Protocol_Arena_CumulativeTimeReward,
			responsePacket: &protos.ArenaCumulativeTimeRewardResponse{
				TimeRewardAmount: 360,
			},
			call: func(ctx context.Context, client *arona.Client, session *arona.UserSession) error {
				resp, err := client.Arena.CumulativeTimeReward(ctx, session)
				if err != nil {
					return err
				}
				Expect(resp.TimeRewardAmount).To(Equal(int64(360)))
				return nil
			},
			assertRequest: func(payloadJSON []byte, session *arona.UserSession) {
				var req protos.ArenaCumulativeTimeRewardRequest
				Expect(json.Unmarshal(payloadJSON, &req)).To(Succeed())
				assertEnvelope(req.RequestPacket, protos.Protocol_Arena_CumulativeTimeReward, session)
			},
		},
		// Cafe (4)
		{
			name:         "Cafe.Interact",
			wantProtocol: protos.Protocol_Cafe_Interact,
			responsePacket: &protos.CafeInteractWithCharacterResponse{
				CafeDB:      &protos.CafeDB{CafeDBId: 101, CafeRank: 6},
				CharacterDB: &protos.CharacterDB{UniqueId: 202, FavorRank: 15},
			},
			call: func(ctx context.Context, client *arona.Client, session *arona.UserSession) error {
				resp, err := client.Cafe.Interact(ctx, session, 101, 202)
				if err != nil {
					return err
				}
				Expect(resp.CafeDB).NotTo(BeNil())
				Expect(resp.CafeDB.CafeDBId).To(Equal(int64(101)))
				Expect(resp.CharacterDB).NotTo(BeNil())
				Expect(resp.CharacterDB.UniqueId).To(Equal(int64(202)))
				Expect(resp.CharacterDB.FavorRank).To(Equal(int32(15)))
				return nil
			},
			assertRequest: func(payloadJSON []byte, session *arona.UserSession) {
				var req protos.CafeInteractWithCharacterRequest
				Expect(json.Unmarshal(payloadJSON, &req)).To(Succeed())
				assertEnvelope(req.RequestPacket, protos.Protocol_Cafe_Interact, session)
				Expect(req.CafeDBId).To(Equal(int64(101)))
				Expect(req.CharacterId).To(Equal(int64(202)))
			},
		},
		{
			name:         "Cafe.Summon",
			wantProtocol: protos.Protocol_Cafe_SummonCharacter,
			responsePacket: &protos.CafeSummonCharacterResponse{
				CafeDB: &protos.CafeDB{CafeDBId: 102, CafeRank: 7},
			},
			call: func(ctx context.Context, client *arona.Client, session *arona.UserSession) error {
				resp, err := client.Cafe.Summon(ctx, session, 102, 303)
				if err != nil {
					return err
				}
				Expect(resp.CafeDB).NotTo(BeNil())
				Expect(resp.CafeDB.CafeDBId).To(Equal(int64(102)))
				Expect(resp.CafeDB.CafeRank).To(Equal(int32(7)))
				return nil
			},
			assertRequest: func(payloadJSON []byte, session *arona.UserSession) {
				var req protos.CafeSummonCharacterRequest
				Expect(json.Unmarshal(payloadJSON, &req)).To(Succeed())
				assertEnvelope(req.RequestPacket, protos.Protocol_Cafe_SummonCharacter, session)
				Expect(req.CafeDBId).To(Equal(int64(102)))
				Expect(req.CharacterServerId).To(Equal(int64(303)))
			},
		},
		{
			name:         "Cafe.SummonByTicket",
			wantProtocol: protos.Protocol_Cafe_SummonCharacterTicketUse,
			responsePacket: &protos.CafeSummonCharacterTicketUseResponse{
				CafeDB: &protos.CafeDB{CafeDBId: 103, CafeRank: 8},
			},
			call: func(ctx context.Context, client *arona.Client, session *arona.UserSession) error {
				resp, err := client.Cafe.SummonByTicket(ctx, session, 103, 404)
				if err != nil {
					return err
				}
				Expect(resp.CafeDB).NotTo(BeNil())
				Expect(resp.CafeDB.CafeDBId).To(Equal(int64(103)))
				Expect(resp.CafeDB.CafeRank).To(Equal(int32(8)))
				return nil
			},
			assertRequest: func(payloadJSON []byte, session *arona.UserSession) {
				var req protos.CafeSummonCharacterTicketUseRequest
				Expect(json.Unmarshal(payloadJSON, &req)).To(Succeed())
				assertEnvelope(req.RequestPacket, protos.Protocol_Cafe_SummonCharacterTicketUse, session)
				Expect(req.CafeDBId).To(Equal(int64(103)))
				Expect(req.CharacterServerId).To(Equal(int64(404)))
			},
		},
		{
			name:         "Cafe.GetInfo",
			wantProtocol: protos.Protocol_Cafe_Get,
			responsePacket: &protos.CafeGetInfoResponse{
				CafeDB:                   &protos.CafeDB{CafeDBId: 104, CafeRank: 9},
				LockedFurnitureUniqueIds: []int64{9001},
			},
			call: func(ctx context.Context, client *arona.Client, session *arona.UserSession) error {
				resp, err := client.Cafe.GetInfo(ctx, session)
				if err != nil {
					return err
				}
				Expect(resp.CafeDB).NotTo(BeNil())
				Expect(resp.CafeDB.CafeDBId).To(Equal(int64(104)))
				Expect(resp.LockedFurnitureUniqueIds).To(Equal([]int64{9001}))
				return nil
			},
			assertRequest: func(payloadJSON []byte, session *arona.UserSession) {
				var req protos.CafeGetInfoRequest
				Expect(json.Unmarshal(payloadJSON, &req)).To(Succeed())
				assertEnvelope(req.RequestPacket, protos.Protocol_Cafe_Get, session)
				Expect(req.AccountServerId).To(Equal(session.AccountServerId))
			},
		},
		// Clan (2 operations; Search exercised with ByName and ByCode mutual exclusion)
		{
			name:         "Clan.Search (ByName)",
			wantProtocol: protos.Protocol_Clan_Search,
			responsePacket: &protos.ClanSearchResponse{
				ClanDBs: []*protos.ClanDB{
					{ClanDBId: 701, ClanName: "Schale", ClanJoinOption: flatdata.ClanJoinOptionPermission},
				},
			},
			call: func(ctx context.Context, client *arona.Client, session *arona.UserSession) error {
				resp, err := client.Clan.Search().
					ByCode("IGNORED").
					ByName("Schale").
					WithJoinOption(flatdata.ClanJoinOptionPermission).
					Execute(ctx, session)
				if err != nil {
					return err
				}
				Expect(resp.ClanDBs).To(HaveLen(1))
				Expect(resp.ClanDBs[0].ClanDBId).To(Equal(int64(701)))
				Expect(resp.ClanDBs[0].ClanName).To(Equal("Schale"))
				return nil
			},
			assertRequest: func(payloadJSON []byte, session *arona.UserSession) {
				var req protos.ClanSearchRequest
				Expect(json.Unmarshal(payloadJSON, &req)).To(Succeed())
				assertEnvelope(req.RequestPacket, protos.Protocol_Clan_Search, session)
				Expect(req.SearchString).To(Equal("Schale"))
				Expect(req.ClanUniqueCode).To(BeEmpty())
				Expect(req.ClanJoinOption).To(Equal(flatdata.ClanJoinOptionPermission))
			},
		},
		{
			name:         "Clan.Search (ByCode)",
			wantProtocol: protos.Protocol_Clan_Search,
			responsePacket: &protos.ClanSearchResponse{
				ClanDBs: []*protos.ClanDB{
					{ClanDBId: 702, ClanName: "Abydos"},
				},
			},
			call: func(ctx context.Context, client *arona.Client, session *arona.UserSession) error {
				resp, err := client.Clan.Search().
					ByName("IGNORED").
					ByCode("CLAN42").
					Execute(ctx, session)
				if err != nil {
					return err
				}
				Expect(resp.ClanDBs).To(HaveLen(1))
				Expect(resp.ClanDBs[0].ClanDBId).To(Equal(int64(702)))
				return nil
			},
			assertRequest: func(payloadJSON []byte, session *arona.UserSession) {
				var req protos.ClanSearchRequest
				Expect(json.Unmarshal(payloadJSON, &req)).To(Succeed())
				assertEnvelope(req.RequestPacket, protos.Protocol_Clan_Search, session)
				Expect(req.SearchString).To(BeEmpty())
				Expect(req.ClanUniqueCode).To(Equal("CLAN42"))
			},
		},
		{
			name:         "Clan.GetMembers",
			wantProtocol: protos.Protocol_Clan_MemberList,
			responsePacket: &protos.ClanMemberListResponse{
				ClanDB: &protos.ClanDB{ClanDBId: 701, ClanName: "Schale"},
				ClanMemberDBs: []*protos.ClanMemberDB{
					{AccountId: 801, AccountNickName: "Sensei", ClanDBId: 701},
				},
			},
			call: func(ctx context.Context, client *arona.Client, session *arona.UserSession) error {
				resp, err := client.Clan.GetMembers(ctx, session, 701)
				if err != nil {
					return err
				}
				Expect(resp.ClanDB).NotTo(BeNil())
				Expect(resp.ClanDB.ClanDBId).To(Equal(int64(701)))
				Expect(resp.ClanMemberDBs).To(HaveLen(1))
				Expect(resp.ClanMemberDBs[0].AccountId).To(Equal(int64(801)))
				Expect(resp.ClanMemberDBs[0].AccountNickName).To(Equal("Sensei"))
				return nil
			},
			assertRequest: func(payloadJSON []byte, session *arona.UserSession) {
				var req protos.ClanMemberListRequest
				Expect(json.Unmarshal(payloadJSON, &req)).To(Succeed())
				assertEnvelope(req.RequestPacket, protos.Protocol_Clan_MemberList, session)
				Expect(req.ClanDBId).To(Equal(int64(701)))
			},
		},
		// EliminateRaid (4)
		{
			name:         "EliminateRaid.GetOpponents",
			wantProtocol: protos.Protocol_EliminateRaid_OpponentList,
			responsePacket: &protos.EliminateRaidOpponentListResponse{
				OpponentUserDBs: []*protos.EliminateRaidUserDB{
					{RaidUserDB: protos.RaidUserDB{AccountId: 901, Rank: 40, Nickname: "Hina"}},
				},
			},
			call: func(ctx context.Context, client *arona.Client, session *arona.UserSession) error {
				resp, err := client.EliminateRaid.WithOpponentRank(40).WithBossGroup(2).Search(
					ctx,
					session,
					func(r *protos.EliminateRaidOpponentListRequest) {
						r.IsUpper = true
					},
				)
				if err != nil {
					return err
				}
				Expect(resp.OpponentUserDBs).To(HaveLen(1))
				Expect(resp.OpponentUserDBs[0].AccountId).To(Equal(int64(901)))
				Expect(resp.OpponentUserDBs[0].Nickname).To(Equal("Hina"))
				return nil
			},
			assertRequest: func(payloadJSON []byte, session *arona.UserSession) {
				var req protos.EliminateRaidOpponentListRequest
				Expect(json.Unmarshal(payloadJSON, &req)).To(Succeed())
				assertEnvelope(req.RequestPacket, protos.Protocol_EliminateRaid_OpponentList, session)
				Expect(req.SearchType).To(Equal(flatdata.RankingSearchTypeRank))
				Expect(req.Rank).To(Equal(int64Ptr(40)))
				Expect(req.BossGroupIndex).To(Equal(int32Ptr(2)))
				Expect(req.IsUpper).To(BeTrue())
			},
		},
		{
			name:         "EliminateRaid.GetLobby",
			wantProtocol: protos.Protocol_EliminateRaid_Lobby,
			responsePacket: &protos.EliminateRaidLobbyResponse{
				SeasonType: flatdata.RaidSeasonTypeOpen,
			},
			call: func(ctx context.Context, client *arona.Client, session *arona.UserSession) error {
				resp, err := client.EliminateRaid.GetLobby(ctx, session)
				if err != nil {
					return err
				}
				Expect(resp.SeasonType).To(Equal(flatdata.RaidSeasonTypeOpen))
				return nil
			},
			assertRequest: func(payloadJSON []byte, session *arona.UserSession) {
				var req protos.EliminateRaidLobbyRequest
				Expect(json.Unmarshal(payloadJSON, &req)).To(Succeed())
				assertEnvelope(req.RequestPacket, protos.Protocol_EliminateRaid_Lobby, session)
			},
		},
		{
			name:         "EliminateRaid.GetBestTeam",
			wantProtocol: protos.Protocol_EliminateRaid_GetBestTeam,
			responsePacket: map[string]any{
				"ServerTimeTicks": 2002,
				"RaidTeamSettingDBsDict": map[string][]*protos.RaidTeamSettingDB{
					"1": {{AccountId: 902, TryNumber: 1, LeaderCharacterUniqueId: 10001}},
				},
			},
			call: func(ctx context.Context, client *arona.Client, session *arona.UserSession) error {
				resp, err := client.EliminateRaid.GetBestTeam(ctx, session, 902)
				if err != nil {
					return err
				}
				Expect(resp.ServerTimeTicks).To(Equal(int64(2002)))
				Expect(resp.RaidTeamSettingDBsDict).NotTo(BeNil())
				teams, ok := resp.RaidTeamSettingDBsDict.Get("1")
				Expect(ok).To(BeTrue())
				Expect(teams).To(HaveLen(1))
				Expect(teams[0].AccountId).To(Equal(int64(902)))
				Expect(teams[0].LeaderCharacterUniqueId).To(Equal(int64(10001)))
				return nil
			},
			assertRequest: func(payloadJSON []byte, session *arona.UserSession) {
				var req protos.EliminateRaidGetBestTeamRequest
				Expect(json.Unmarshal(payloadJSON, &req)).To(Succeed())
				assertEnvelope(req.RequestPacket, protos.Protocol_EliminateRaid_GetBestTeam, session)
				Expect(req.SearchAccountId).To(Equal(int64(902)))
			},
		},
		{
			name:         "EliminateRaid.GetRankingIndex",
			wantProtocol: protos.Protocol_EliminateRaid_RankingIndex,
			responsePacket: &protos.EliminateRaidRankingIndexResponse{
				RankBrackets: []*protos.RaidRankBracket{
					{Difficulty: flatdata.DifficultyInsane, BossGroupIndex: int32Ptr(2), RankCount: 1000},
				},
			},
			call: func(ctx context.Context, client *arona.Client, session *arona.UserSession) error {
				resp, err := client.EliminateRaid.GetRankingIndex(ctx, session)
				if err != nil {
					return err
				}
				Expect(resp.RankBrackets).To(HaveLen(1))
				Expect(resp.RankBrackets[0].Difficulty).To(Equal(flatdata.DifficultyInsane))
				Expect(resp.RankBrackets[0].BossGroupIndex).To(Equal(int32Ptr(2)))
				Expect(resp.RankBrackets[0].RankCount).To(Equal(int64(1000)))
				return nil
			},
			assertRequest: func(payloadJSON []byte, session *arona.UserSession) {
				var req protos.EliminateRaidRankingIndexRequest
				Expect(json.Unmarshal(payloadJSON, &req)).To(Succeed())
				assertEnvelope(req.RequestPacket, protos.Protocol_EliminateRaid_RankingIndex, session)
			},
		},
		// Friend (3)
		{
			name:         "Friend.GetDetail",
			wantProtocol: protos.Protocol_Friend_GetFriendDetailedInfo,
			responsePacket: &protos.FriendGetFriendDetailedInfoResponse{
				Nickname:   "Yuuka",
				Level:      90,
				FriendCode: "ABC12345",
			},
			call: func(ctx context.Context, client *arona.Client, session *arona.UserSession) error {
				resp, err := client.Friend.GetDetail(ctx, session, 601)
				if err != nil {
					return err
				}
				Expect(resp.Nickname).To(Equal("Yuuka"))
				Expect(resp.Level).To(Equal(int64(90)))
				Expect(resp.FriendCode).To(Equal("ABC12345"))
				return nil
			},
			assertRequest: func(payloadJSON []byte, session *arona.UserSession) {
				var req protos.FriendGetFriendDetailedInfoRequest
				Expect(json.Unmarshal(payloadJSON, &req)).To(Succeed())
				assertEnvelope(req.RequestPacket, protos.Protocol_Friend_GetFriendDetailedInfo, session)
				Expect(req.FriendAccountId).To(Equal(int64(601)))
			},
		},
		{
			name:         "Friend.BulkGet",
			wantProtocol: protos.Protocol_Friend_ListByIds,
			responsePacket: &protos.FriendListByIdsResponse{
				ListResult: []*protos.FriendDB{
					{AccountId: 601, Nickname: "Yuuka"},
					{AccountId: 602, Nickname: "Noa"},
				},
			},
			call: func(ctx context.Context, client *arona.Client, session *arona.UserSession) error {
				resp, err := client.Friend.BulkGet(ctx, session, []int64{601, 602})
				if err != nil {
					return err
				}
				Expect(resp.ListResult).To(HaveLen(2))
				Expect(resp.ListResult[0].AccountId).To(Equal(int64(601)))
				Expect(resp.ListResult[1].Nickname).To(Equal("Noa"))
				return nil
			},
			assertRequest: func(payloadJSON []byte, session *arona.UserSession) {
				var req protos.FriendListByIdsRequest
				Expect(json.Unmarshal(payloadJSON, &req)).To(Succeed())
				assertEnvelope(req.RequestPacket, protos.Protocol_Friend_ListByIds, session)
				Expect(req.TargetAccountIds).To(Equal([]int64{601, 602}))
			},
		},
		{
			name:         "Friend.Search",
			wantProtocol: protos.Protocol_Friend_Search,
			responsePacket: &protos.FriendSearchResponse{
				SearchResult: []*protos.FriendDB{
					{AccountId: 603, Nickname: "Koyuki"},
				},
			},
			call: func(ctx context.Context, client *arona.Client, session *arona.UserSession) error {
				resp, err := client.Friend.Search().
					ByCode("XYZ98765").
					WithLevelOption(flatdata.FriendSearchLevelOptionLevel81To90).
					Execute(ctx, session)
				if err != nil {
					return err
				}
				Expect(resp.SearchResult).To(HaveLen(1))
				Expect(resp.SearchResult[0].AccountId).To(Equal(int64(603)))
				Expect(resp.SearchResult[0].Nickname).To(Equal("Koyuki"))
				return nil
			},
			assertRequest: func(payloadJSON []byte, session *arona.UserSession) {
				var req protos.FriendSearchRequest
				Expect(json.Unmarshal(payloadJSON, &req)).To(Succeed())
				assertEnvelope(req.RequestPacket, protos.Protocol_Friend_Search, session)
				Expect(req.FriendCode).To(Equal("XYZ98765"))
				Expect(req.LevelOption).To(Equal(flatdata.FriendSearchLevelOptionLevel81To90))
			},
		},
		// Raid (4 operations; OpponentList exercised with Rank and Score builders)
		{
			name:         "Raid.GetOpponents (Rank)",
			wantProtocol: protos.Protocol_Raid_OpponentList,
			responsePacket: &protos.RaidOpponentListResponse{
				OpponentUserDBs: []*protos.SingleRaidUserDB{
					{RaidUserDB: protos.RaidUserDB{AccountId: 1101, Rank: 5, Nickname: "Mika"}},
				},
			},
			call: func(ctx context.Context, client *arona.Client, session *arona.UserSession) error {
				resp, err := client.Raid.WithOpponentRank(5).Search(ctx, session)
				if err != nil {
					return err
				}
				Expect(resp.OpponentUserDBs).To(HaveLen(1))
				Expect(resp.OpponentUserDBs[0].AccountId).To(Equal(int64(1101)))
				Expect(resp.OpponentUserDBs[0].Nickname).To(Equal("Mika"))
				return nil
			},
			assertRequest: func(payloadJSON []byte, session *arona.UserSession) {
				var req protos.RaidOpponentListRequest
				Expect(json.Unmarshal(payloadJSON, &req)).To(Succeed())
				assertEnvelope(req.RequestPacket, protos.Protocol_Raid_OpponentList, session)
				Expect(req.SearchType).To(Equal(flatdata.RankingSearchTypeRank))
				Expect(req.Rank).To(Equal(int64Ptr(5)))
			},
		},
		{
			name:         "Raid.GetOpponents (Score)",
			wantProtocol: protos.Protocol_Raid_OpponentList,
			responsePacket: &protos.RaidOpponentListResponse{
				OpponentUserDBs: []*protos.SingleRaidUserDB{
					{RaidUserDB: protos.RaidUserDB{AccountId: 1105, BestRankingPoint: 39000000}},
				},
			},
			call: func(ctx context.Context, client *arona.Client, session *arona.UserSession) error {
				resp, err := client.Raid.WithOpponentScore(39000000).Search(ctx, session)
				if err != nil {
					return err
				}
				Expect(resp.OpponentUserDBs).To(HaveLen(1))
				Expect(resp.OpponentUserDBs[0].BestRankingPoint).To(Equal(int64(39000000)))
				return nil
			},
			assertRequest: func(payloadJSON []byte, session *arona.UserSession) {
				var req protos.RaidOpponentListRequest
				Expect(json.Unmarshal(payloadJSON, &req)).To(Succeed())
				assertEnvelope(req.RequestPacket, protos.Protocol_Raid_OpponentList, session)
				Expect(req.SearchType).To(Equal(flatdata.RankingSearchTypeScore))
				Expect(req.Score).To(Equal(int64Ptr(39000000)))
			},
		},
		{
			name:         "Raid.Lobby",
			wantProtocol: protos.Protocol_Raid_Lobby,
			responsePacket: &protos.RaidLobbyResponse{
				SeasonType: flatdata.RaidSeasonTypeOpen,
			},
			call: func(ctx context.Context, client *arona.Client, session *arona.UserSession) error {
				resp, err := client.Raid.Lobby(ctx, session)
				if err != nil {
					return err
				}
				Expect(resp.SeasonType).To(Equal(flatdata.RaidSeasonTypeOpen))
				return nil
			},
			assertRequest: func(payloadJSON []byte, session *arona.UserSession) {
				var req protos.RaidLobbyRequest
				Expect(json.Unmarshal(payloadJSON, &req)).To(Succeed())
				assertEnvelope(req.RequestPacket, protos.Protocol_Raid_Lobby, session)
			},
		},
		{
			name:         "Raid.GetBestTeam",
			wantProtocol: protos.Protocol_Raid_GetBestTeam,
			responsePacket: &protos.RaidGetBestTeamResponse{
				RaidTeamSettingDBs: []*protos.RaidTeamSettingDB{
					{AccountId: 1102, TryNumber: 1, LeaderCharacterUniqueId: 10000},
				},
			},
			call: func(ctx context.Context, client *arona.Client, session *arona.UserSession) error {
				resp, err := client.Raid.GetBestTeam(ctx, session, 1102)
				if err != nil {
					return err
				}
				Expect(resp.RaidTeamSettingDBs).To(HaveLen(1))
				Expect(resp.RaidTeamSettingDBs[0].AccountId).To(Equal(int64(1102)))
				Expect(resp.RaidTeamSettingDBs[0].LeaderCharacterUniqueId).To(Equal(int64(10000)))
				return nil
			},
			assertRequest: func(payloadJSON []byte, session *arona.UserSession) {
				var req protos.RaidGetBestTeamRequest
				Expect(json.Unmarshal(payloadJSON, &req)).To(Succeed())
				assertEnvelope(req.RequestPacket, protos.Protocol_Raid_GetBestTeam, session)
				Expect(req.SearchAccountId).To(Equal(int64(1102)))
			},
		},
		{
			name:         "Raid.GetRankingIndex",
			wantProtocol: protos.Protocol_Raid_RankingIndex,
			responsePacket: &protos.RaidRankingIndexResponse{
				RankBrackets: []*protos.RaidRankBracket{
					{Difficulty: flatdata.DifficultyTorment, RankCount: 5000},
				},
			},
			call: func(ctx context.Context, client *arona.Client, session *arona.UserSession) error {
				resp, err := client.Raid.GetRankingIndex(ctx, session)
				if err != nil {
					return err
				}
				Expect(resp.RankBrackets).To(HaveLen(1))
				Expect(resp.RankBrackets[0].Difficulty).To(Equal(flatdata.DifficultyTorment))
				Expect(resp.RankBrackets[0].RankCount).To(Equal(int64(5000)))
				return nil
			},
			assertRequest: func(payloadJSON []byte, session *arona.UserSession) {
				var req protos.RaidRankingIndexRequest
				Expect(json.Unmarshal(payloadJSON, &req)).To(Succeed())
				assertEnvelope(req.RequestPacket, protos.Protocol_Raid_RankingIndex, session)
			},
		},
		// Shop (1)
		{
			name:         "Shop.BuyMerchandise",
			wantProtocol: protos.Protocol_Shop_BuyMerchandise,
			responsePacket: &protos.ShopBuyMerchandiseResponse{
				ShopProductDB: &protos.ShopProductDB{
					EventContentId: 901,
					ShopExcelId:    42,
					PurchaseCount:  3,
				},
			},
			call: func(ctx context.Context, client *arona.Client, session *arona.UserSession) error {
				resp, err := client.Shop.BuyMerchandise(ctx, session, arona.ShopMerchandise{
					IsRefreshGoods: true,
					ShopUniqueID:   42,
					GoodsID:        777,
					PurchaseCount:  3,
				})
				if err != nil {
					return err
				}
				Expect(resp.ShopProductDB).NotTo(BeNil())
				Expect(resp.ShopProductDB.EventContentId).To(Equal(int64(901)))
				Expect(resp.ShopProductDB.ShopExcelId).To(Equal(int64(42)))
				Expect(resp.ShopProductDB.PurchaseCount).To(Equal(int64(3)))
				return nil
			},
			assertRequest: func(payloadJSON []byte, session *arona.UserSession) {
				var req protos.ShopBuyMerchandiseRequest
				Expect(json.Unmarshal(payloadJSON, &req)).To(Succeed())
				assertEnvelope(req.RequestPacket, protos.Protocol_Shop_BuyMerchandise, session)
				Expect(req.IsRefreshGoods).To(BeTrue())
				Expect(req.ShopUniqueId).To(Equal(int64(42)))
				Expect(req.GoodsId).To(Equal(int64(777)))
				Expect(req.PurchaseCount).To(Equal(int64(3)))
			},
		},
	}

	It("sends each of the 21 service operations once with its expected protocol, payload, and decoded response", func() {
		distinctProtocols := make(map[protos.Protocol]struct{}, len(cases))

		for i, tc := range cases {
			By(tc.name)
			distinctProtocols[tc.wantProtocol] = struct{}{}

			var captured []capturedRequest
			var seenHosts []string
			var rawBodies []*trackingBody

			httpClient := &http.Client{
				Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
					Expect(req.Context().Value(ctxKey{})).To(Equal(tc.name), "operation %s context", tc.name)
					seenHosts = append(seenHosts, req.URL.Host)
					decoded, err := decodeMultipartRequest(req, 0xD9)
					Expect(err).NotTo(HaveOccurred(), "operation %s", tc.name)
					captured = append(captured, decoded)

					responseBytes, err := marshalResponseData(tc.wantProtocol.String(), tc.responsePacket)
					Expect(err).NotTo(HaveOccurred(), "operation %s", tc.name)
					body := newTrackingBody(responseBytes)
					rawBodies = append(rawBodies, body)
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     make(http.Header),
						Body:       body,
					}, nil
				}),
			}

			client := arona.NewClient(nil, httpClient).WithServer(arona.ServerTaiwan)
			session := newTestSession(4000+int64(i), initialRequestCount)
			ctx := context.WithValue(context.Background(), ctxKey{}, tc.name)

			Expect(tc.call(ctx, client, session)).To(Succeed(), "operation %s", tc.name)
			Expect(captured).To(HaveLen(1), "operation %s should send exactly once", tc.name)
			Expect(seenHosts).To(Equal([]string{client.GameURL.Host}), "operation %s host", tc.name)
			Expect(rawBodies).To(HaveLen(1))
			Expect(rawBodies[0].CloseCount()).To(Equal(int32(1)), "operation %s raw body close", tc.name)
			Expect(session.RequestCount).To(Equal(initialRequestCount+1), "operation %s request count", tc.name)

			wire := captured[0]
			Expect(wire.EncodedProtocol).To(Equal(encoder.Encode(tc.wantProtocol, wire.Checksum)), "operation %s encoded protocol", tc.name)
			tc.assertRequest(wire.PayloadJSON, session)
		}

		Expect(distinctProtocols).To(HaveLen(21))
	})
})

var _ = Describe("Game service error handling", func() {
	It("does not send a request on build failure and preserves the underlying error with operation context", func() {
		serializeErr := errors.New("synthetic serializer failure")
		transportCalls := 0
		httpClient := &http.Client{
			Transport: roundTripperFunc(func(_ *http.Request) (*http.Response, error) {
				transportCalls++
				return nil, errors.New("transport should not be called")
			}),
		}

		client := arona.NewClient(nil, httpClient).WithServer(arona.ServerTaiwan)
		client.JSONSerializer = &failingJSONSerializer{serializeErr: serializeErr}
		session := newTestSession(5001, 20)

		interactResp, interactErr := client.Cafe.Interact(context.Background(), session, 1, 2)
		Expect(interactResp).To(BeNil())
		Expect(errors.Is(interactErr, serializeErr)).To(BeTrue(), "expected wrapped serialize error, got %v", interactErr)
		Expect(interactErr.Error()).To(ContainSubstring(protos.Protocol_Cafe_Interact.String()))
		Expect(interactErr.Error()).To(ContainSubstring("create"))

		membersResp, membersErr := client.Clan.GetMembers(context.Background(), session, 701)
		Expect(membersResp).To(BeNil())
		Expect(errors.Is(membersErr, serializeErr)).To(BeTrue(), "expected wrapped serialize error, got %v", membersErr)
		Expect(membersErr.Error()).To(ContainSubstring(protos.Protocol_Clan_MemberList.String()))
		Expect(membersErr.Error()).To(ContainSubstring("create"))

		Expect(transportCalls).To(Equal(0))
		Expect(session.RequestCount).To(Equal(int64(20)))
	})

	It("does not retry transport errors and wraps the root cause with operation context", func() {
		transportErr := errors.New("synthetic network failure")
		transportCalls := 0
		httpClient := &http.Client{
			Transport: roundTripperFunc(func(_ *http.Request) (*http.Response, error) {
				transportCalls++
				return nil, transportErr
			}),
		}

		client := arona.NewClient(nil, httpClient).WithServer(arona.ServerTaiwan)
		session := newTestSession(5002, 30)

		resp, err := client.Shop.BuyMerchandise(context.Background(), session, arona.ShopMerchandise{
			ShopUniqueID:  42,
			GoodsID:       777,
			PurchaseCount: 1,
		})
		Expect(resp).To(BeNil())
		Expect(errors.Is(err, transportErr)).To(BeTrue(), "expected wrapped transport error, got %v", err)
		Expect(err.Error()).To(ContainSubstring(protos.Protocol_Shop_BuyMerchandise.String()))
		Expect(err.Error()).NotTo(ContainSubstring("create"))
		Expect(transportCalls).To(Equal(1))
		Expect(session.RequestCount).To(Equal(int64(30)))
	})

	It("preserves InvalidSessionError and ErrWebAPIError through errors.As without retrying", func() {
		cases := []struct {
			name        string
			code        protos.WebAPIErrorCode
			reason      string
			wantSession bool
			wantProto   protos.Protocol
			call        func(*arona.Client, *arona.UserSession) error
		}{
			{
				name:        "InvalidSessionError",
				code:        protos.WebAPIErrorCode_InvalidSession,
				reason:      "expired session",
				wantSession: true,
				wantProto:   protos.Protocol_Arena_DailyReward,
				call: func(c *arona.Client, s *arona.UserSession) error {
					resp, err := c.Arena.DailyReward(context.Background(), s)
					Expect(resp).To(BeNil())
					return err
				},
			},
			{
				name:        "ErrWebAPIError",
				code:        protos.WebAPIErrorCode_InternalServerError,
				reason:      "backend unavailable",
				wantSession: false,
				wantProto:   protos.Protocol_Cafe_SummonCharacter,
				call: func(c *arona.Client, s *arona.UserSession) error {
					resp, err := c.Cafe.Summon(context.Background(), s, 10, 20)
					Expect(resp).To(BeNil())
					return err
				},
			},
		}

		for _, tc := range cases {
			By(tc.name)
			transportCalls := 0
			httpClient := &http.Client{
				Transport: roundTripperFunc(func(_ *http.Request) (*http.Response, error) {
					transportCalls++
					responseBytes, err := marshalResponseData("Error", &protos.ErrorPacket{
						ErrorCode: tc.code,
						Reason:    tc.reason,
					})
					Expect(err).NotTo(HaveOccurred())
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     make(http.Header),
						Body:       newTrackingBody(responseBytes),
					}, nil
				}),
			}

			client := arona.NewClient(nil, httpClient).WithServer(arona.ServerTaiwan)
			session := newTestSession(5003, 40)

			err := tc.call(client, session)
			Expect(err).To(HaveOccurred())
			Expect(transportCalls).To(Equal(1))
			Expect(err.Error()).To(ContainSubstring(tc.wantProto.String()))

			var invalidSessionErr *arona.InvalidSessionError
			Expect(errors.As(err, &invalidSessionErr)).To(Equal(tc.wantSession))
			if tc.wantSession {
				Expect(invalidSessionErr.Code()).To(Equal(tc.code))
			}

			var webAPIErr *arona.ErrWebAPIError
			Expect(errors.As(err, &webAPIErr)).To(BeTrue())
			Expect(webAPIErr.Code()).To(Equal(tc.code))
			Expect(webAPIErr.Packet.Reason).To(Equal(tc.reason))
		}
	})
})
