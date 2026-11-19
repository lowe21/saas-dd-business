package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	OrderCurrentReq struct {
		g.Meta `method:"post" path:"/order/current" auth:"true" security:"jwt" tags:"用户" summary:"当前订单"`
		*jwt.Payload
	}
	OrderCurrentRes struct {
		OrderID string `json:"orderID" description:"订单编号"`
	}
)
