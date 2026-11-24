package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	OrderCancelReq struct {
		g.Meta `method:"post" path:"/order/cancel" auth:"true" security:"jwt" tags:"司机" summary:"取消订单"`
		*jwt.Payload
		OrderID       string `json:"orderID"       valid:"required"                description:"订单编号"`
		OrderIDSuffix string `json:"orderIDSuffix" valid:"required|max-length:4"   description:"订单编号后四位"`
		CancelReason  string `json:"cancelReason"  valid:"required|max-length:100" description:"取消原因"`
	}
	OrderCancelRes struct {
		CancelCountLeft int `json:"cancelCountLeft" description:"剩余取消次数"`
	}
)
