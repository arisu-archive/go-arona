package arona

import (
	"context"
	"errors"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
	"github.com/arisu-archive/arona-protos/protos"
)

type RaidService service

type RaidOpponentListRequestWrapper struct {
	*protos.RaidOpponentListRequest
}

const raidOpponentListOp = gameOperation[RaidOpponentListRequestWrapper, protos.RaidOpponentListResponse](
	protos.Protocol_Raid_OpponentList,
)

func (w RaidOpponentListRequestWrapper) Packet() *protos.RequestPacket {
	return &w.RequestPacket
}

var ErrRaidSearchType = errors.New("invalid raid opponent search type")

type RaidOpponentListRequestBuilder struct {
	service *RaidService
	payload RaidOpponentListRequestWrapper
}

type RaidOpponentListOption func(*protos.RaidOpponentListRequest)

func (b RaidOpponentListRequestBuilder) Search(
	ctx context.Context,
	session *UserSession,
) (*protos.RaidOpponentListResponse, error) {
	return b.service.GetOpponents(ctx, session, b.payload)
}

func (s *RaidService) WithOpponentRank(rank int64) RaidOpponentListRequestBuilder {
	return RaidOpponentListRequestBuilder{
		service: s,
		payload: RaidOpponentListRequestWrapper{
			RaidOpponentListRequest: &protos.RaidOpponentListRequest{
				SearchType: flatdata.RankingSearchTypeRank,
				Rank:       &rank,
			},
		},
	}
}

func (s *RaidService) WithOpponentScore(score int64) RaidOpponentListRequestBuilder {
	return RaidOpponentListRequestBuilder{
		service: s,
		payload: RaidOpponentListRequestWrapper{
			RaidOpponentListRequest: &protos.RaidOpponentListRequest{
				SearchType: flatdata.RankingSearchTypeScore,
				Score:      &score,
			},
		},
	}
}

func (s *RaidService) GetOpponents(
	ctx context.Context,
	session *UserSession,
	payload RaidOpponentListRequestWrapper,
) (*protos.RaidOpponentListResponse, error) {
	return raidOpponentListOp.execute(ctx, s.client, session, payload)
}

type RaidLobbyRequestWrapper struct {
	*protos.RaidLobbyRequest
}

const raidLobbyOp = gameOperation[RaidLobbyRequestWrapper, protos.RaidLobbyResponse](
	protos.Protocol_Raid_Lobby,
)

func (w RaidLobbyRequestWrapper) Packet() *protos.RequestPacket {
	return &w.RequestPacket
}

func (s *RaidService) Lobby(ctx context.Context, session *UserSession) (*protos.RaidLobbyResponse, error) {
	param := RaidLobbyRequestWrapper{
		RaidLobbyRequest: &protos.RaidLobbyRequest{},
	}
	return raidLobbyOp.execute(ctx, s.client, session, param)
}

type RaidGetBestTeamRequestWrapper struct {
	*protos.RaidGetBestTeamRequest
}

const raidGetBestTeamOp = gameOperation[RaidGetBestTeamRequestWrapper, protos.RaidGetBestTeamResponse](
	protos.Protocol_Raid_GetBestTeam,
)

func (w RaidGetBestTeamRequestWrapper) Packet() *protos.RequestPacket {
	return &w.RequestPacket
}

func (s *RaidService) GetBestTeam(ctx context.Context, session *UserSession, accountID int64) (*protos.RaidGetBestTeamResponse, error) {
	param := RaidGetBestTeamRequestWrapper{
		RaidGetBestTeamRequest: &protos.RaidGetBestTeamRequest{
			SearchAccountId: accountID,
		},
	}
	return raidGetBestTeamOp.execute(ctx, s.client, session, param)
}

type RaidRankingIndexRequestWrapper struct {
	*protos.RaidRankingIndexRequest
}

const raidRankingIndexOp = gameOperation[RaidRankingIndexRequestWrapper, protos.RaidRankingIndexResponse](
	protos.Protocol_Raid_RankingIndex,
)

func (w RaidRankingIndexRequestWrapper) Packet() *protos.RequestPacket {
	return &w.RequestPacket
}

func (s *RaidService) GetRankingIndex(ctx context.Context, session *UserSession) (*protos.RaidRankingIndexResponse, error) {
	param := RaidRankingIndexRequestWrapper{
		RaidRankingIndexRequest: &protos.RaidRankingIndexRequest{},
	}
	return raidRankingIndexOp.execute(ctx, s.client, session, param)
}
