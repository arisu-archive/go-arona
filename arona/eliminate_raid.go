package arona

import (
	"context"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
	"github.com/arisu-archive/arona-protos/protos"
)

type EliminateRaidService service

type EliminateRaidOpponentListRequestWrapper struct {
	*protos.EliminateRaidOpponentListRequest
}

const eliminateRaidOpponentListOp = gameOperation[EliminateRaidOpponentListRequestWrapper, protos.EliminateRaidOpponentListResponse](
	protos.Protocol_EliminateRaid_OpponentList,
)

func (w EliminateRaidOpponentListRequestWrapper) Packet() *protos.RequestPacket {
	return &w.RequestPacket
}

type EliminateRaidOpponentListOption func(*protos.EliminateRaidOpponentListRequest)

type EliminateRaidOpponentListRequestBuilder struct {
	service *EliminateRaidService
	payload EliminateRaidOpponentListRequestWrapper
}

func cloneEliminateRaidOpponentListRequest(src *protos.EliminateRaidOpponentListRequest) *protos.EliminateRaidOpponentListRequest {
	if src == nil {
		return &protos.EliminateRaidOpponentListRequest{}
	}
	dst := *src
	if src.Rank != nil {
		v := *src.Rank
		dst.Rank = &v
	}
	if src.Score != nil {
		v := *src.Score
		dst.Score = &v
	}
	if src.BossGroupIndex != nil {
		v := *src.BossGroupIndex
		dst.BossGroupIndex = &v
	}
	if src.ModifiedServerTime__DebugOnly != nil {
		v := *src.ModifiedServerTime__DebugOnly
		dst.ModifiedServerTime__DebugOnly = &v
	}
	if src.SessionKey != nil {
		v := *src.SessionKey
		dst.SessionKey = &v
	}
	return &dst
}

func (b EliminateRaidOpponentListRequestBuilder) WithBossGroup(bossGroup int32) EliminateRaidOpponentListRequestBuilder {
	b.payload.BossGroupIndex = &bossGroup
	return b
}

func (b EliminateRaidOpponentListRequestBuilder) Search(
	ctx context.Context,
	session *UserSession,
	opts ...EliminateRaidOpponentListOption,
) (*protos.EliminateRaidOpponentListResponse, error) {
	cloned := EliminateRaidOpponentListRequestWrapper{
		EliminateRaidOpponentListRequest: cloneEliminateRaidOpponentListRequest(b.payload.EliminateRaidOpponentListRequest),
	}
	return b.service.GetOpponents(ctx, session, cloned, opts...)
}

func (s *EliminateRaidService) WithOpponentRank(rank int64) EliminateRaidOpponentListRequestBuilder {
	return EliminateRaidOpponentListRequestBuilder{
		service: s,
		payload: EliminateRaidOpponentListRequestWrapper{
			EliminateRaidOpponentListRequest: &protos.EliminateRaidOpponentListRequest{
				SearchType: flatdata.RankingSearchTypeRank,
				Rank:       &rank,
			},
		},
	}
}

func (s *EliminateRaidService) WithOpponentScore(score int64) EliminateRaidOpponentListRequestBuilder {
	return EliminateRaidOpponentListRequestBuilder{
		service: s,
		payload: EliminateRaidOpponentListRequestWrapper{
			EliminateRaidOpponentListRequest: &protos.EliminateRaidOpponentListRequest{
				SearchType: flatdata.RankingSearchTypeScore,
				Score:      &score,
			},
		},
	}
}

func (s *EliminateRaidService) GetOpponents(
	ctx context.Context,
	session *UserSession,
	payload EliminateRaidOpponentListRequestWrapper,
	opts ...EliminateRaidOpponentListOption,
) (*protos.EliminateRaidOpponentListResponse, error) {
	for _, o := range opts {
		o(payload.EliminateRaidOpponentListRequest)
	}
	return eliminateRaidOpponentListOp.execute(ctx, s.client, session, payload)
}

type EliminateRaidLobbyRequestWrapper struct {
	*protos.EliminateRaidLobbyRequest
}

const eliminateRaidLobbyOp = gameOperation[EliminateRaidLobbyRequestWrapper, protos.EliminateRaidLobbyResponse](
	protos.Protocol_EliminateRaid_Lobby,
)

func (w EliminateRaidLobbyRequestWrapper) Packet() *protos.RequestPacket {
	return &w.RequestPacket
}

func (s *EliminateRaidService) GetLobby(ctx context.Context, session *UserSession) (*protos.EliminateRaidLobbyResponse, error) {
	param := EliminateRaidLobbyRequestWrapper{
		EliminateRaidLobbyRequest: &protos.EliminateRaidLobbyRequest{},
	}
	return eliminateRaidLobbyOp.execute(ctx, s.client, session, param)
}

type EliminateRaidGetBestTeamRequestWrapper struct {
	*protos.EliminateRaidGetBestTeamRequest
}

const eliminateRaidGetBestTeamOp = gameOperation[EliminateRaidGetBestTeamRequestWrapper, protos.EliminateRaidGetBestTeamResponse](
	protos.Protocol_EliminateRaid_GetBestTeam,
)

func (w EliminateRaidGetBestTeamRequestWrapper) Packet() *protos.RequestPacket {
	return &w.RequestPacket
}

func (s *EliminateRaidService) GetBestTeam(ctx context.Context, session *UserSession, accountID int64) (*protos.EliminateRaidGetBestTeamResponse, error) {
	param := EliminateRaidGetBestTeamRequestWrapper{
		EliminateRaidGetBestTeamRequest: &protos.EliminateRaidGetBestTeamRequest{
			SearchAccountId: accountID,
		},
	}
	return eliminateRaidGetBestTeamOp.execute(ctx, s.client, session, param)
}

type EliminateRaidRankingIndexRequestWrapper struct {
	*protos.EliminateRaidRankingIndexRequest
}

const eliminateRaidRankingIndexOp = gameOperation[EliminateRaidRankingIndexRequestWrapper, protos.EliminateRaidRankingIndexResponse](
	protos.Protocol_EliminateRaid_RankingIndex,
)

func (w EliminateRaidRankingIndexRequestWrapper) Packet() *protos.RequestPacket {
	return &w.RequestPacket
}

func (s *EliminateRaidService) GetRankingIndex(ctx context.Context, session *UserSession) (*protos.EliminateRaidRankingIndexResponse, error) {
	param := EliminateRaidRankingIndexRequestWrapper{
		EliminateRaidRankingIndexRequest: &protos.EliminateRaidRankingIndexRequest{},
	}
	return eliminateRaidRankingIndexOp.execute(ctx, s.client, session, param)
}
