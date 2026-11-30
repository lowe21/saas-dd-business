package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	OrderRealtimeInfoReq struct {
		g.Meta `method:"post" path:"/order/realtime/info" auth:"true" security:"jwt" tags:"司机" summary:"订单实时信息"`
		*jwt.Payload
		OrderID string `json:"orderID" valid:"required" description:"订单编号"`
	}
	OrderRealtimeInfoRes struct {
		OriginAddress        string  `json:"originAddress"        description:"出发地"`
		OriginLongitude      float64 `json:"originLongitude"      description:"出发地经度"`
		OriginLatitude       float64 `json:"originLatitude"       description:"出发地纬度"`
		DestinationAddress   string  `json:"destinationAddress"   description:"目的地"`
		DestinationLongitude float64 `json:"destinationLongitude" description:"目的地经度"`
		DestinationLatitude  float64 `json:"destinationLatitude"  description:"目的地纬度"`
		TotalAmount          float64 `json:"totalAmount"          description:"总金额；单位：元"`
		Status               string  `json:"status"               description:"状态；ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=已到达出发地，WAITING=等候中，DRIVING=行驶中，WAITING_MIDWAY=中途等候，ARRIVED_DESTINATION=已到达目的地，UNPAID=未支付，PAID=已支付，CANCELLED=已取消"`
	}
)
