// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	"saas-dd-business/internal/service/dto"
)

type (
	IOrder interface {
		// CreateByUser 用户下单
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.UserID: 用户编号
		//   - in.OrderType: 订单类型；MYSELF=给自己叫，FRIEND=帮朋友叫
		//   - in.PassengerPhoneNumber: 乘车人手机号码
		//   - in.OriginAddress: 出发地
		//   - in.OriginLongitude: 出发地经度
		//   - in.OriginLatitude: 出发地纬度
		//   - in.DestinationAddress: 目的地
		//   - in.DestinationLongitude: 目的地经度
		//   - in.DestinationLatitude: 目的地纬度
		//   - in.EstimateID: 预估编号
		//   - in.PaymentType: 支付类型；ORDERER=下单人支付，PASSENGER=乘车人支付
		//
		// 返回:
		//   - out.OrderID: 订单编号
		//   - err: 错误
		CreateByUser(ctx context.Context, in *dto.OrderCreateByUserIn) (out *dto.OrderCreateByUserOut, err error)
		// PrepareCreate 准备下单
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.Now: 当前时间
		//   - in.UserID: 用户编号
		//   - in.OrderType: 订单类型；MYSELF=给自己叫，FRIEND=帮朋友叫
		//   - in.PassengerPhoneNumber: 乘车人手机号码
		//   - in.OriginAddress: 出发地
		//   - in.OriginLongitude: 出发地经度
		//   - in.OriginLatitude: 出发地纬度
		//   - in.DestinationAddress: 目的地
		//   - in.DestinationLongitude: 目的地经度
		//   - in.DestinationLatitude: 目的地纬度
		//   - in.EstimateID: 预估编号
		//   - in.PaymentType: 支付类型；ORDERER=下单人支付，PASSENGER=乘车人支付
		//
		// 返回:
		//   - out.UserID: 用户编号
		//   - out.OrdererPhoneNumber: 下单人手机号码
		//   - out.OrdererName: 下单人名称
		//   - out.PassengerPhoneNumber: 乘车人手机号码
		//   - out.PassengerName: 乘车人名称
		//   - out.PaymentType: 支付类型；ORDERER=下单人支付，PASSENGER=乘车人支付
		//   - err: 错误
		PrepareCreate(ctx context.Context, in *dto.OrderPrepareCreateIn) (out *dto.OrderPrepareCreateOut, err error)
	}
)

var (
	localOrder IOrder
)

func Order() IOrder {
	if localOrder == nil {
		panic("implement not found for interface IOrder, forgot register?")
	}
	return localOrder
}

func RegisterOrder(i IOrder) {
	localOrder = i
}
