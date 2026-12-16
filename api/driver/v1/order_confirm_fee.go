package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	OrderConfirmFeeReq struct {
		g.Meta `method:"post" path:"/order/confirm/fee" auth:"true" security:"jwt" tags:"司机" summary:"确认订单费用"`
		*jwt.Payload
		OrderID        string  `json:"orderID"        valid:"required"                   description:"订单编号"`
		FrontPhoto     string  `json:"frontPhoto"     valid:""                           description:"车辆前面照片"`
		BackPhoto      string  `json:"backPhoto"      valid:""                           description:"车辆后面照片"`
		LeftPhoto      string  `json:"leftPhoto"      valid:""                           description:"车辆左侧照片"`
		RightPhoto     string  `json:"rightPhoto"     valid:""                           description:"车辆右侧照片"`
		PlatePhoto     string  `json:"platePhoto"     valid:""                           description:"车牌照片"`
		VinPhoto       string  `json:"vinPhoto"       valid:""                           description:"车架号照片"`
		DashboardPhoto string  `json:"dashboardPhoto" valid:""                           description:"仪表照片"`
		InteriorPhoto  string  `json:"interiorPhoto"  valid:""                           description:"内饰照片"`
		TrunkPhoto     string  `json:"trunkPhoto"     valid:""                           description:"后备箱照片"`
		OtherFee       float64 `json:"otherFee"       valid:"min:0"                      description:"其他费用；单位：元"`
		FeeDescribe    string  `json:"feeDescribe"    valid:"max-length:50"              description:"费用描述"`
		PaymentMethod  string  `json:"paymentMethod"  valid:"required|in:ONLINE,OFFLINE" description:"支付方式；ONLINE=线上支付，OFFLINE=线下支付"`
	}
	OrderConfirmFeeRes struct{}
)
