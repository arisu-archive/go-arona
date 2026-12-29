package arona

import (
	"context"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"
	"github.com/arisu-archive/arona-protos/protos"
)

type ClanService service

type ClanSearchRequestWrapper struct {
	*protos.ClanSearchRequest
}

const clanSearchOp = gameOperation[ClanSearchRequestWrapper, protos.ClanSearchResponse](
	protos.Protocol_Clan_Search,
)

func (w ClanSearchRequestWrapper) Packet() *protos.RequestPacket {
	return &w.RequestPacket
}

type ClanSearchRequestBuilder struct {
	service *ClanService
	payload ClanSearchRequestWrapper
}

func (s *ClanService) Search() ClanSearchRequestBuilder {
	return ClanSearchRequestBuilder{
		service: s,
		payload: ClanSearchRequestWrapper{
			ClanSearchRequest: &protos.ClanSearchRequest{},
		},
	}
}

func (b ClanSearchRequestBuilder) ByName(name string) ClanSearchRequestBuilder {
	// Mutually exclusive with ByCode
	b.payload.ClanUniqueCode = ""
	b.payload.SearchString = name
	return b
}

func (b ClanSearchRequestBuilder) ByCode(code string) ClanSearchRequestBuilder {
	// Mutually exclusive with ByName
	b.payload.SearchString = ""
	b.payload.ClanUniqueCode = code
	return b
}

func (b ClanSearchRequestBuilder) WithJoinOption(option flatdata.ClanJoinOption) ClanSearchRequestBuilder {
	b.payload.ClanJoinOption = option
	return b
}

func (b ClanSearchRequestBuilder) Execute(
	ctx context.Context,
	session *UserSession,
) (*protos.ClanSearchResponse, error) {
	return clanSearchOp.execute(ctx, b.service.client, session, b.payload)
}

type ClanMemberListRequestWrapper struct {
	*protos.ClanMemberListRequest
}

const clanMemberListOp = gameOperation[ClanMemberListRequestWrapper, protos.ClanMemberListResponse](
	protos.Protocol_Clan_MemberList,
)

func (w ClanMemberListRequestWrapper) Packet() *protos.RequestPacket {
	return &w.RequestPacket
}

func (s *ClanService) GetMembers(
	ctx context.Context,
	session *UserSession,
	clanID int64,
) (*protos.ClanMemberListResponse, error) {
	param := ClanMemberListRequestWrapper{
		ClanMemberListRequest: &protos.ClanMemberListRequest{
			ClanDBId: clanID,
		},
	}
	return clanMemberListOp.execute(ctx, s.client, session, param)
}
