package arona

import (
	"context"

	"github.com/arisu-archive/arona-protos/protos"
)

type CafeService service

type CafeInteractRequestWrapper struct {
	*protos.CafeInteractWithCharacterRequest
}

const cafeInteractOp = gameOperation[CafeInteractRequestWrapper, protos.CafeInteractWithCharacterResponse](
	protos.Protocol_Cafe_Interact,
)

func (w CafeInteractRequestWrapper) Packet() *protos.RequestPacket {
	return &w.RequestPacket
}

func (c *CafeService) Interact(ctx context.Context, session *UserSession, cafeID, characterID int64) (*protos.CafeInteractWithCharacterResponse, error) {
	param := CafeInteractRequestWrapper{
		&protos.CafeInteractWithCharacterRequest{
			CafeDBId:    cafeID,
			CharacterId: characterID,
		},
	}
	return cafeInteractOp.execute(ctx, c.client, session, param)
}

type CafeSummonCharacterRequestWrapper struct {
	*protos.CafeSummonCharacterRequest
}

const cafeSummonOp = gameOperation[CafeSummonCharacterRequestWrapper, protos.CafeSummonCharacterResponse](
	protos.Protocol_Cafe_SummonCharacter,
)

func (w CafeSummonCharacterRequestWrapper) Packet() *protos.RequestPacket {
	return &w.RequestPacket
}

func (c *CafeService) Summon(ctx context.Context, session *UserSession, cafeID, characterServerID int64) (*protos.CafeSummonCharacterResponse, error) {
	param := CafeSummonCharacterRequestWrapper{
		&protos.CafeSummonCharacterRequest{
			CafeDBId:          cafeID,
			CharacterServerId: characterServerID,
		},
	}
	return cafeSummonOp.execute(ctx, c.client, session, param)
}

type CafeSummonCharacterTicketUseRequestWrapper struct {
	*protos.CafeSummonCharacterTicketUseRequest
}

const cafeSummonByTicketOp = gameOperation[CafeSummonCharacterTicketUseRequestWrapper, protos.CafeSummonCharacterTicketUseResponse](
	protos.Protocol_Cafe_SummonCharacterTicketUse,
)

func (w CafeSummonCharacterTicketUseRequestWrapper) Packet() *protos.RequestPacket {
	return &w.RequestPacket
}

func (c *CafeService) SummonByTicket(ctx context.Context, session *UserSession, cafeID, characterServerID int64) (*protos.CafeSummonCharacterTicketUseResponse, error) {
	param := CafeSummonCharacterTicketUseRequestWrapper{
		&protos.CafeSummonCharacterTicketUseRequest{
			CafeDBId:          cafeID,
			CharacterServerId: characterServerID,
		},
	}
	return cafeSummonByTicketOp.execute(ctx, c.client, session, param)
}

type CafeGetInfoRequestWrapper struct {
	*protos.CafeGetInfoRequest
}

const cafeGetInfoOp = gameOperation[CafeGetInfoRequestWrapper, protos.CafeGetInfoResponse](
	protos.Protocol_Cafe_Get,
)

func (w CafeGetInfoRequestWrapper) Packet() *protos.RequestPacket {
	return &w.RequestPacket
}

func (c *CafeService) GetInfo(ctx context.Context, session *UserSession) (*protos.CafeGetInfoResponse, error) {
	param := CafeGetInfoRequestWrapper{
		&protos.CafeGetInfoRequest{
			AccountServerId: session.AccountServerId,
		},
	}
	return cafeGetInfoOp.execute(ctx, c.client, session, param)
}
