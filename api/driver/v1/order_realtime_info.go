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
		OriginAddress          string  `json:"originAddress"          description:"出发地"`
		OriginLongitude        float64 `json:"originLongitude"        description:"出发地经度"`
		OriginLatitude         float64 `json:"originLatitude"         description:"出发地纬度"`
		DestinationAddress     string  `json:"destinationAddress"     description:"目的地"`
		DestinationLongitude   float64 `json:"destinationLongitude"   description:"目的地经度"`
		DestinationLatitude    float64 `json:"destinationLatitude"    description:"目的地纬度"`
		ModeName               string  `json:"modeName"               description:"模式名称"`
		DirectionPolicy        string  `json:"directionPolicy"        description:"导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少"`
		IsUploadAroundPhoto    bool    `json:"isUploadAroundPhoto"    description:"是否上传车辆四周照片"`
		IsUploadPlatePhoto     bool    `json:"isUploadPlatePhoto"     description:"是否上传车牌照片"`
		IsUploadVinPhoto       bool    `json:"isUploadVinPhoto"       description:"是否上传车架号照片"`
		IsUploadDashboardPhoto bool    `json:"isUploadDashboardPhoto" description:"是否上传仪表照片"`
		IsUploadInteriorPhoto  bool    `json:"isUploadInteriorPhoto"  description:"是否上传内饰照片"`
		IsUploadTrunkPhoto     bool    `json:"isUploadTrunkPhoto"     description:"是否上传后备箱照片"`
		TotalAmount            float64 `json:"totalAmount"            description:"总金额；单位：元"`
		Status                 string  `json:"status"                 description:"状态；ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=到达出发地，WAITING=等候中，DRIVING=行驶中，ARRIVED_DESTINATION=到达目的地，UNPAID=未支付，PAID=已支付，CANCELLED=已取消"`
	}
)
