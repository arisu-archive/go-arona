package arona

import (
	"context"

	"github.com/arisu-archive/arona-protos/protos"
)

type ArenaService service

type ArenaRankListRequestWrapper struct {
	*protos.ArenaRankListRequest
}

const arenaRankListOp = gameOperation[ArenaRankListRequestWrapper, protos.ArenaRankListResponse](
	protos.Protocol_Arena_RankList,
)

func (w ArenaRankListRequestWrapper) Packet() *protos.RequestPacket {
	return &w.RequestPacket
}

func (s *ArenaService) GetRanks(
	ctx context.Context,
	session *UserSession,
	rank int32,
	count int32,
) (*protos.ArenaRankListResponse, error) {
	param := ArenaRankListRequestWrapper{
		ArenaRankListRequest: &protos.ArenaRankListRequest{
			StartIndex: rank,
			Count:      count,
		},
	}
	return arenaRankListOp.execute(ctx, s.client, session, param)
}

type ArenaDailyRewardRequestWrapper struct {
	*protos.ArenaDailyRewardRequest
}

const arenaDailyRewardOp = gameOperation[ArenaDailyRewardRequestWrapper, protos.ArenaDailyRewardResponse](
	protos.Protocol_Arena_DailyReward,
)

func (w ArenaDailyRewardRequestWrapper) Packet() *protos.RequestPacket {
	return &w.RequestPacket
}

func (s *ArenaService) DailyReward(ctx context.Context, session *UserSession) (*protos.ArenaDailyRewardResponse, error) {
	param := ArenaDailyRewardRequestWrapper{
		ArenaDailyRewardRequest: &protos.ArenaDailyRewardRequest{},
	}
	return arenaDailyRewardOp.execute(ctx, s.client, session, param)
}

type ArenaCumulativeTimeRewardRequestWrapper struct {
	*protos.ArenaCumulativeTimeRewardRequest
}

const arenaCumulativeTimeRewardOp = gameOperation[ArenaCumulativeTimeRewardRequestWrapper, protos.ArenaCumulativeTimeRewardResponse](
	protos.Protocol_Arena_CumulativeTimeReward,
)

func (w ArenaCumulativeTimeRewardRequestWrapper) Packet() *protos.RequestPacket {
	return &w.RequestPacket
}

func (s *ArenaService) CumulativeTimeReward(ctx context.Context, session *UserSession) (*protos.ArenaCumulativeTimeRewardResponse, error) {
	param := ArenaCumulativeTimeRewardRequestWrapper{
		ArenaCumulativeTimeRewardRequest: &protos.ArenaCumulativeTimeRewardRequest{},
	}
	return arenaCumulativeTimeRewardOp.execute(ctx, s.client, session, param)
}
