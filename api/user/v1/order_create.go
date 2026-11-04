package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	OrderCreateReq struct {
		g.Meta `method:"post" path:"/order/create" auth:"true" security:"jwt" tags:"用户" summary:"下单"`
		*jwt.Payload
		OrderType            string  `json:"orderType"            valid:"required|in:MYSELF,FRIEND"                                             description:"订单类型；MYSELF=给自己叫，FRIEND=帮朋友叫"`
		PassengerPhoneNumber string  `json:"passengerPhoneNumber" valid:"required-if:orderType,FRIEND|phone-loose"                              description:"乘车人手机号码"`
		OriginAddress        string  `json:"originAddress"        valid:"required|max-length:100"                                               description:"出发地"`
		OriginLongitude      float64 `json:"originLongitude"      valid:"required|between:-180,180"                                             description:"出发地经度"`
		OriginLatitude       float64 `json:"originLatitude"       valid:"required|between:-90,90"                                               description:"出发地纬度"`
		DestinationAddress   string  `json:"destinationAddress"   valid:"required-with:destinationLongitude,destinationLatitude|max-length:100" description:"目的地"`
		DestinationLongitude float64 `json:"destinationLongitude" valid:"required-with:destinationAddress,destinationLatitude|between:-180,180" description:"目的地经度"`
		DestinationLatitude  float64 `json:"destinationLatitude"  valid:"required-with:destinationAddress,destinationLongitude|between:-90,90"  description:"目的地纬度"`
		EstimateID           string  `json:"estimateID"           valid:""                                                                      description:"预估编号"`
		PaymentType          string  `json:"paymentType"          valid:"required-if:orderType,FRIEND|in:ORDERER,PASSENGER"                     description:"支付类型；ORDERER=下单人支付，PASSENGER=乘车人支付"`
	}
	OrderCreateRes struct {
		OrderID string `json:"orderID" description:"订单编号"`
	}
)
