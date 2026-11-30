package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	OrderAcceptReq struct {
		g.Meta `method:"post" path:"/order/accept" auth:"true" security:"jwt" tags:"司机" summary:"接单"`
		*jwt.Payload
		OrderID string `json:"orderID" valid:"required" description:"订单编号"`
	}
	OrderAcceptRes struct{}
)
