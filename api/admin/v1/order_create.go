package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	OrderCreateReq struct {
		g.Meta `method:"post" path:"/order/create" auth:"true" security:"jwt" tags:"管理员" summary:"下单"`
		*jwt.Payload
		RegionID             string  `json:"regionID"             valid:"required"                                                              description:"区域编号"`
		ModeID               string  `json:"modeID"               valid:"required"                                                              description:"模式编号"`
		UserPhoneNumber      string  `json:"userPhoneNumber"      valid:"required|phone-loose"                                                  description:"用户手机号码"`
		OriginAddress        string  `json:"originAddress"        valid:"required|max-length:100"                                               description:"出发地"`
		OriginLongitude      float64 `json:"originLongitude"      valid:"required|between:73,136"                                               description:"出发地经度"`
		OriginLatitude       float64 `json:"originLatitude"       valid:"required|between:3,54"                                                 description:"出发地纬度"`
		DestinationAddress   string  `json:"destinationAddress"   valid:"required-with:destinationLongitude,destinationLatitude|max-length:100" description:"目的地"`
		DestinationLongitude float64 `json:"destinationLongitude" valid:"required-with:destinationAddress,destinationLatitude|between:73,136"   description:"目的地经度"`
		DestinationLatitude  float64 `json:"destinationLatitude"  valid:"required-with:destinationAddress,destinationLongitude|between:3,54"    description:"目的地纬度"`
		EstimateID           string  `json:"estimateID"           valid:""                                                                      description:"预估编号"`
		DispatchPolicy       string  `json:"dispatchPolicy"       valid:"required|in:SYSTEM,MIXED,GRAB"                                         description:"派单策略；SYSTEM=系统派单，MIXED=混合派单，GRAB=抢单"`
	}
	OrderCreateRes struct {
		OrderID string `json:"orderID" description:"订单编号"`
	}
)
