package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	OrderInfoReq struct {
		g.Meta `method:"post" path:"/order/info" auth:"true" security:"jwt" tags:"管理员" summary:"订单信息"`
		*jwt.Payload
		OrderID string `json:"orderID" valid:"required" description:"订单编号"`
	}
	OrderInfoRes struct {
		OrderType            string  `json:"orderType"            description:"订单类型；MYSELF=给自己叫，FRIEND=帮朋友叫"`
		OrderSource          string  `json:"orderSource"          description:"订单来源；USER=用户下单，DRIVER=司机下单，ADMIN=后台下单，CHANNEL=渠道订单"`
		RegionName           string  `json:"regionName"           description:"区域名称"`
		OrdererPhoneNumber   string  `json:"ordererPhoneNumber"   description:"下单人手机号码"`
		OrdererName          string  `json:"ordererName"          description:"下单人名称"`
		PassengerPhoneNumber string  `json:"passengerPhoneNumber" description:"乘车人手机号码"`
		PassengerName        string  `json:"passengerName"        description:"乘车人名称"`
		OriginAddress        string  `json:"originAddress"        description:"出发地"`
		OriginLongitude      float64 `json:"originLongitude"      description:"出发地经度"`
		OriginLatitude       float64 `json:"originLatitude"       description:"出发地纬度"`
		DestinationAddress   string  `json:"destinationAddress"   description:"目的地"`
		DestinationLongitude float64 `json:"destinationLongitude" description:"目的地经度"`
		DestinationLatitude  float64 `json:"destinationLatitude"  description:"目的地纬度"`
		EndAddress           string  `json:"endAddress"           description:"结束地"`
		EndLongitude         float64 `json:"endLongitude"         description:"结束地经度"`
		EndLatitude          float64 `json:"endLatitude"          description:"结束地纬度"`
		EstimateID           string  `json:"estimateID"           description:"预估编号"`
		ModeName             string  `json:"modeName"             description:"模式名称"`
		DispatchPolicy       string  `json:"dispatchPolicy"       description:"派单策略；SYSTEM=系统派单，MIXED=混合派单，GRAB=抢单"`
		DriverPhoneNumber    string  `json:"driverPhoneNumber"    description:"司机手机号码"`
		DriverName           string  `json:"driverName"           description:"司机名称"`
		PaymentType          string  `json:"paymentType"          description:"支付类型；ORDERER=下单人支付，PASSENGER=乘车人支付"`
		PaymentMethod        string  `json:"paymentMethod"        description:"支付方式；ONLINE=线上支付，OFFLINE=线下支付"`
		PaymentAmount        float64 `json:"paymentAmount"        description:"支付金额；单位：元"`
		OrderAmount          float64 `json:"orderAmount"          description:"订单金额；单位：元"`
		TotalAmount          float64 `json:"totalAmount"          description:"总金额；单位：元"`
		IsEvaluate           bool    `json:"isEvaluate"           description:"是否已评价"`
		IsInvoice            bool    `json:"isInvoice"            description:"是否已开票"`
		Status               string  `json:"status"               description:"状态；CREATED=已下单，DISPATCHING=派单中，ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=到达出发地，WAITING=等候中，DRIVING=行驶中，ARRIVED_DESTINATION=到达目的地，UNPAID=未支付，PAID=已支付，CANCELLED=已取消"`
		CancelType           string  `json:"cancelType"           description:"取消类型；USER=用户取消，DRIVER=司机取消，ADMIN=后台取消，SYSTEM=系统取消"`
		CancelReason         string  `json:"cancelReason"         description:"取消原因"`
		DispatchingAt        string  `json:"dispatchingAt"        description:"派单时间"`
		AcceptedAt           string  `json:"acceptedAt"           description:"接单时间"`
		GoingOriginAt        string  `json:"goingOriginAt"        description:"前往出发地时间"`
		ArrivedOriginAt      string  `json:"arrivedOriginAt"      description:"到达出发地时间"`
		WaitingAt            string  `json:"waitingAt"            description:"等候时间"`
		DrivingAt            string  `json:"drivingAt"            description:"行驶时间"`
		ArrivedDestinationAt string  `json:"arrivedDestinationAt" description:"到达目的地时间"`
		PaidAt               string  `json:"paidAt"               description:"支付时间"`
		CancelledAt          string  `json:"cancelledAt"          description:"取消时间"`
		CreatedAt            string  `json:"createdAt"            description:"创建时间"`
	}
)
