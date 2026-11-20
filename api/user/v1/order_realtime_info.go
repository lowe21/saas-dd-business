package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	OrderRealtimeInfoReq struct {
		g.Meta `method:"post" path:"/order/realtime/info" auth:"true" security:"jwt" tags:"用户" summary:"订单实时信息"`
		*jwt.Payload
		OrderID string `json:"orderID" valid:"required" description:"订单编号"`
	}
	OrderRealtimeInfoRes struct {
		OriginAddress        string                  `json:"originAddress"        description:"出发地"`
		OriginLongitude      float64                 `json:"originLongitude"      description:"出发地经度"`
		OriginLatitude       float64                 `json:"originLatitude"       description:"出发地纬度"`
		DestinationAddress   string                  `json:"destinationAddress"   description:"目的地"`
		DestinationLongitude float64                 `json:"destinationLongitude" description:"目的地经度"`
		DestinationLatitude  float64                 `json:"destinationLatitude"  description:"目的地纬度"`
		FeeDetails           []*OrderRealtimeFeeItem `json:"feeDetails"           description:"费用明细"`
		TotalAmount          float64                 `json:"totalAmount"          description:"总金额；单位：元"`
		Status               string                  `json:"status"               description:"状态；CREATED=已下单，DISPATCHING=派单中，ACCEPTED=已接单，READIED=已就位，WAITING=等候中，DRIVING=行驶中，WAITING_MIDWAY=中途等候，ARRIVED=已到达，UNPAID=未支付，PAID=已支付，CANCELLED=已取消"`
		DriverInfo           *OrderDriverInfo        `json:"driverInfo"           description:"司机信息"`
		DriverLocation       *OrderDriverLocation    `json:"driverLocation"       description:"司机定位"`
	}
	OrderRealtimeFeeItem struct {
		FeeCode     string  `json:"feeCode"     description:"费用编码"`
		FeeName     string  `json:"feeName"     description:"费用名称"`
		FeeDescribe string  `json:"feeDescribe" description:"费用描述"`
		FeeAmount   float64 `json:"feeAmount"   description:"费用金额；单位：元"`
	}
	OrderDriverInfo struct {
		DriverID     string  `json:"driverID"     description:"司机编号"`
		PhoneNumber  string  `json:"phoneNumber"  description:"手机号码"`
		Name         string  `json:"name"         description:"名称"`
		Rate         float64 `json:"rate"         description:"评分"`
		ServiceCount int     `json:"serviceCount" description:"服务次数"`
	}
	OrderDriverLocation struct {
		Longitude float64 `json:"longitude" description:"经度"`
		Latitude  float64 `json:"latitude"  description:"纬度"`
	}
)
