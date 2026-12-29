package arona

import (
	"context"

	"github.com/arisu-archive/arona-protos/protos"
)

type ShopService service

type ShopBuyMerchandiseRequestWrapper struct {
	*protos.ShopBuyMerchandiseRequest
}

const shopBuyMerchandiseOp = gameOperation[ShopBuyMerchandiseRequestWrapper, protos.ShopBuyMerchandiseResponse](
	protos.Protocol_Shop_BuyMerchandise,
)

func (w ShopBuyMerchandiseRequestWrapper) Packet() *protos.RequestPacket {
	return &w.RequestPacket
}

type ShopMerchandise struct {
	IsRefreshGoods bool
	ShopUniqueID   int64
	GoodsID        int64
	PurchaseCount  int64
}

func (s *ShopService) BuyMerchandise(ctx context.Context, session *UserSession, m ShopMerchandise) (*protos.ShopBuyMerchandiseResponse, error) {
	param := ShopBuyMerchandiseRequestWrapper{
		&protos.ShopBuyMerchandiseRequest{
			IsRefreshGoods: m.IsRefreshGoods,
			ShopUniqueId:   m.ShopUniqueID,
			GoodsId:        m.GoodsID,
			PurchaseCount:  m.PurchaseCount,
		},
	}
	return shopBuyMerchandiseOp.execute(ctx, s.client, session, param)
}
