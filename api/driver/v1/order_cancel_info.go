package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	OrderCancelInfoReq struct {
		g.Meta `method:"post" path:"/order/cancel/info" auth:"true" security:"jwt" tags:"司机" summary:"订单取消信息"`
		*jwt.Payload
		OrderID string `json:"orderID" valid:"required" description:"订单编号"`
	}
	OrderCancelInfoRes struct {
		CancelCountLeft int `json:"cancelCountLeft" description:"剩余取消次数"`
	}
)
