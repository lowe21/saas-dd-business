package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	OrderReq struct {
		g.Meta `method:"post" path:"/order" auth:"true" security:"jwt" tags:"用户" summary:"订单"`
		*jwt.Payload
	}
	OrderRes struct {
		OrderID string `json:"orderID" description:"订单编号"`
	}
)
