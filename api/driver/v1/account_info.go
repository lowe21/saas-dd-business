package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	AccountInfoReq struct {
		g.Meta `method:"post" path:"/account/info" auth:"true" security:"jwt" tags:"司机" summary:"账户信息"`
		*jwt.Payload
	}
	AccountInfoRes struct {
		Balance           float64 `json:"balance"           description:"余额；单位：元"`
		WithdrawingAmount float64 `json:"withdrawingAmount" description:"提现中金额；单位：元"`
		WithdrawnAmount   float64 `json:"withdrawnAmount"   description:"已提现金额；单位：元"`
		TotalOrderCount   int     `json:"totalOrderCount"   description:"总订单数"`
		TotalIncomeAmount float64 `json:"totalIncomeAmount" description:"总收入金额；单位：元"`
	}
)
