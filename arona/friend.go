package arona

import (
	"context"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
	"github.com/arisu-archive/arona-protos/protos"
)

type FriendService service

type FriendGetFriendDetailedInfoRequestWrapper struct {
	*protos.FriendGetFriendDetailedInfoRequest
}

const friendGetDetailOp = gameOperation[FriendGetFriendDetailedInfoRequestWrapper, protos.FriendGetFriendDetailedInfoResponse](
	protos.Protocol_Friend_GetFriendDetailedInfo,
)

func (w FriendGetFriendDetailedInfoRequestWrapper) Packet() *protos.RequestPacket {
	return &w.RequestPacket
}

func (s *FriendService) GetDetail(ctx context.Context, session *UserSession, accountID int64) (*protos.FriendGetFriendDetailedInfoResponse, error) {
	param := FriendGetFriendDetailedInfoRequestWrapper{
		&protos.FriendGetFriendDetailedInfoRequest{
			FriendAccountId: accountID,
		},
	}
	return friendGetDetailOp.execute(ctx, s.client, session, param)
}

type FriendListByIdsRequestWrapper struct {
	*protos.FriendListByIdsRequest
}

const friendListByIDsOp = gameOperation[FriendListByIdsRequestWrapper, protos.FriendListByIdsResponse](
	protos.Protocol_Friend_ListByIds,
)

func (w FriendListByIdsRequestWrapper) Packet() *protos.RequestPacket {
	return &w.RequestPacket
}

func (s *FriendService) BulkGet(ctx context.Context, session *UserSession, accountID []int64) (*protos.FriendListByIdsResponse, error) {
	param := FriendListByIdsRequestWrapper{
		&protos.FriendListByIdsRequest{
			TargetAccountIds: accountID,
		},
	}
	return friendListByIDsOp.execute(ctx, s.client, session, param)
}

type FriendSearchRequestWrapper struct {
	*protos.FriendSearchRequest
}

const friendSearchOp = gameOperation[FriendSearchRequestWrapper, protos.FriendSearchResponse](
	protos.Protocol_Friend_Search,
)

func (w FriendSearchRequestWrapper) Packet() *protos.RequestPacket {
	return &w.RequestPacket
}

type FriendSearchRequestBuilder struct {
	service *FriendService
	payload FriendSearchRequestWrapper
}

func (s *FriendService) Search() FriendSearchRequestBuilder {
	return FriendSearchRequestBuilder{
		service: s,
		payload: FriendSearchRequestWrapper{
			FriendSearchRequest: &protos.FriendSearchRequest{},
		},
	}
}

func (b FriendSearchRequestBuilder) ByCode(friendCode string) FriendSearchRequestBuilder {
	b.payload.FriendCode = friendCode
	return b
}

func (b FriendSearchRequestBuilder) WithLevelOption(option flatdata.FriendSearchLevelOption) FriendSearchRequestBuilder {
	b.payload.LevelOption = option
	return b
}

func (b FriendSearchRequestBuilder) Execute(ctx context.Context, session *UserSession) (*protos.FriendSearchResponse, error) {
	return friendSearchOp.execute(ctx, b.service.client, session, b.payload)
}
