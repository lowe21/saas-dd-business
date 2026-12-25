package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	OrderInfoReq struct {
		g.Meta `method:"post" path:"/order/info" auth:"true" security:"jwt" tags:"用户" summary:"订单信息"`
		*jwt.Payload
		OrderID string `json:"orderID" valid:"required" description:"订单编号"`
	}
	OrderInfoRes struct {
		OriginAddress        string  `json:"originAddress"        description:"出发地"`
		OriginLongitude      float64 `json:"originLongitude"      description:"出发地经度"`
		OriginLatitude       float64 `json:"originLatitude"       description:"出发地纬度"`
		DestinationAddress   string  `json:"destinationAddress"   description:"目的地"`
		DestinationLongitude float64 `json:"destinationLongitude" description:"目的地经度"`
		DestinationLatitude  float64 `json:"destinationLatitude"  description:"目的地纬度"`
		EndAddress           string  `json:"endAddress"           description:"结束地"`
		EndLongitude         float64 `json:"endLongitude"         description:"结束地经度"`
		EndLatitude          float64 `json:"endLatitude"          description:"结束地纬度"`
		DriverID             string  `json:"driverID"             description:"司机编号"`
		DriverName           string  `json:"driverName"           description:"司机名称"`
		PaymentMethod        string  `json:"paymentMethod"        description:"支付方式；ONLINE=线上支付，OFFLINE=线下支付"`
		PaymentAmount        float64 `json:"paymentAmount"        description:"支付金额；单位：元"`
		OrderAmount          float64 `json:"orderAmount"          description:"订单金额；单位：元"`
		TotalAmount          float64 `json:"totalAmount"          description:"总金额；单位：元"`
		IsEvaluate           bool    `json:"isEvaluate"           description:"是否已评价"`
		IsInvoice            bool    `json:"isInvoice"            description:"是否已开票"`
		Status               string  `json:"status"               description:"状态；CREATED=已下单，DISPATCHING=派单中，ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=到达出发地，WAITING=等候中，DRIVING=行驶中，ARRIVED_DESTINATION=到达目的地，UNPAID=未支付，PAID=已支付，CANCELLED=已取消"`
		PaidAt               string  `json:"paidAt"               description:"支付时间"`
		CancelledAt          string  `json:"cancelledAt"          description:"取消时间"`
		CreatedAt            string  `json:"createdAt"            description:"创建时间"`
	}
)
