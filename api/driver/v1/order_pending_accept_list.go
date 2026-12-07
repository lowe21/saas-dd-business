package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	OrderPendingAcceptListReq struct {
		g.Meta `method:"post" path:"/order/pending/accept/list" auth:"true" security:"jwt" tags:"司机" summary:"待接订单列表"`
		*jwt.Payload
	}
	OrderPendingAcceptListRes struct {
		List []*OrderPendingAcceptItem `json:"list" description:"列表"`
	}
	OrderPendingAcceptItem struct {
		OrderID            string `json:"orderID"            description:"订单编号"`
		OriginAddress      string `json:"originAddress"      description:"出发地"`
		DestinationAddress string `json:"destinationAddress" description:"目的地"`
	}
)
