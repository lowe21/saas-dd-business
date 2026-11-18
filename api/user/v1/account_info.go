package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	AccountInfoReq struct {
		g.Meta `method:"post" path:"/account/info" auth:"true" security:"jwt" tags:"用户" summary:"账户信息"`
		*jwt.Payload
	}
	AccountInfoRes struct {
		Balance            float64 `json:"balance"            description:"余额；单位：元"`
		TotalOrderCount    int     `json:"totalOrderCount"    description:"总订单数"`
		TotalPaymentAmount float64 `json:"totalPaymentAmount" description:"总支付金额；单位：元"`
	}
)
