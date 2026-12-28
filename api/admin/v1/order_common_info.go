package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	OrderCommissionInfoReq struct {
		g.Meta `method:"post" path:"/order/commission/info" auth:"true" security:"jwt" tags:"管理员" summary:"订单抽成信息"`
		*jwt.Payload
		OrderID string `json:"orderID" valid:"required" description:"订单编号"`
	}
	OrderCommissionInfoRes struct {
		CommissionRatio      float64 `json:"commissionRatio"      description:"抽成比例；单位：百分比/单"`
		CommissionFee        float64 `json:"commissionFee"        description:"抽成费用；单位：元/单"`
		ExtraCommissionRatio float64 `json:"extraCommissionRatio" description:"额外抽成比例；单位：百分比/单"`
		ExtraCommissionFee   float64 `json:"extraCommissionFee"   description:"额外抽成费用；单位：元/单"`
		CommissionAmount     float64 `json:"commissionAmount"     description:"抽成金额；单位：元"`
	}
)
