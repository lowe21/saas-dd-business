package dto

import (
	"github.com/gogf/gf/v2/os/gtime"
)

type (
	OrderCreateByUserIn struct {
		UserID               string  // 用户编号
		OrderType            string  // 订单类型；MYSELF=给自己叫，FRIEND=帮朋友叫
		PassengerPhoneNumber string  // 乘车人手机号码
		OriginAddress        string  // 出发地
		OriginLongitude      float64 // 出发地经度
		OriginLatitude       float64 // 出发地纬度
		DestinationAddress   string  // 目的地
		DestinationLongitude float64 // 目的地经度
		DestinationLatitude  float64 // 目的地纬度
		EstimateID           string  // 预估编号
		PaymentType          string  // 支付类型；ORDERER=下单人支付，PASSENGER=乘车人支付
	}
	OrderCreateByUserOut struct {
		OrderID string // 订单编号
	}
)

type (
	OrderPrepareCreateIn struct {
		Now                  *gtime.Time // 当前时间
		UserID               string      // 用户编号
		OrderType            string      // 订单类型；MYSELF=给自己叫，FRIEND=帮朋友叫
		PassengerPhoneNumber string      // 乘车人手机号码
		OriginAddress        string      // 出发地
		OriginLongitude      float64     // 出发地经度
		OriginLatitude       float64     // 出发地纬度
		DestinationAddress   string      // 目的地
		DestinationLongitude float64     // 目的地经度
		DestinationLatitude  float64     // 目的地纬度
		EstimateID           string      // 预估编号
		PaymentType          string      // 支付类型；ORDERER=下单人支付，PASSENGER=乘车人支付
	}
	OrderPrepareCreateOut struct {
		UserID               string // 用户编号
		OrdererPhoneNumber   string // 下单人手机号码
		OrdererName          string // 下单人名称
		PassengerPhoneNumber string // 乘车人手机号码
		PassengerName        string // 乘车人名称
		PaymentType          string // 支付类型；ORDERER=下单人支付，PASSENGER=乘车人支付
	}
)
