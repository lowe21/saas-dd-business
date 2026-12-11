package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	OrderConfirmFeeReq struct {
		g.Meta `method:"post" path:"/order/confirm/fee" auth:"true" security:"jwt" tags:"司机" summary:"确认订单费用"`
		*jwt.Payload
		OrderID       string  `json:"orderID"       valid:"required"                   description:"订单编号"`
		OtherFee      float64 `json:"otherFee"      valid:"min:0"                      description:"其他费用；单位：元"`
		FeeDescribe   string  `json:"feeDescribe"   valid:"max-length:50"              description:"费用描述"`
		PaymentMethod string  `json:"paymentMethod" valid:"required|in:ONLINE,OFFLINE" description:"支付方式；ONLINE=线上支付，OFFLINE=线下支付"`
	}
	OrderConfirmFeeRes struct{}
)
