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
	INotice interface {
		// DriverOrderAccept 通知司机接单
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//   - in.OrderID: 订单编号
		//   - in.OriginAddress: 出发地
		//   - in.DestinationAddress: 目的地
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		DriverOrderAccept(ctx context.Context, in *dto.NoticeDriverOrderAcceptIn) (out *dto.NoticeDriverOrderAcceptOut, err error)
		// DriverOrderBillingInfo 通知司机订单计费信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//   - in.OrderID: 订单编号
		//   - in.DrivingMileage: 行驶里程；单位：公里
		//   - in.DrivingDuration: 行驶时长；单位：分钟
		//   - in.WaitingDuration: 等候时长；单位：分钟
		//   - in.TotalAmount: 总金额；单位：元
		//   - in.Version: 版本
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		DriverOrderBillingInfo(ctx context.Context, in *dto.NoticeDriverOrderBillingInfoIn) (out *dto.NoticeDriverOrderBillingInfoOut, err error)
		// DriverOrderGrab 通知司机抢单
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//   - in.OrderID: 订单编号
		//   - in.OriginAddress: 出发地
		//   - in.DestinationAddress: 目的地
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		DriverOrderGrab(ctx context.Context, in *dto.NoticeDriverOrderGrabIn) (out *dto.NoticeDriverOrderGrabOut, err error)
		// DriverOrderStatusChanged 通知司机订单状态已变更
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//   - in.OrderID: 订单编号
		//   - in.Status: 状态；ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=到达出发地，WAITING=等候中，DRIVING=行驶中，ARRIVED_DESTINATION=到达目的地，UNPAID=未支付，CANCELLED=已取消
		//   - in.CancelType: 取消类型；USER=用户取消，ADMIN=后台取消
		//   - in.CancelReason: 取消原因
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		DriverOrderStatusChanged(ctx context.Context, in *dto.NoticeDriverOrderStatusChangedIn) (out *dto.NoticeDriverOrderStatusChangedOut, err error)
		// UserOrderBillingInfo 通知用户订单计费信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.UserID: 用户编号
		//   - in.OrderID: 订单编号
		//   - in.DrivingMileage: 行驶里程；单位：公里
		//   - in.DrivingDuration: 行驶时长；单位：分钟
		//   - in.WaitingDuration: 等候时长；单位：分钟
		//   - in.TotalAmount: 总金额；单位：元
		//   - in.Version: 版本
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		UserOrderBillingInfo(ctx context.Context, in *dto.NoticeUserOrderBillingInfoIn) (out *dto.NoticeUserOrderBillingInfoOut, err error)
		// UserOrderPay 通知用户支付订单
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.UserID: 用户编号
		//   - in.OrderID: 订单编号
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		UserOrderPay(ctx context.Context, in *dto.NoticeUserOrderPayIn) (out *dto.NoticeUserOrderPayOut, err error)
		// UserOrderStatusChanged 通知用户订单状态已变更
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.UserID: 用户编号
		//   - in.OrderID: 订单编号
		//   - in.Status: 状态；ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=到达出发地，WAITING=等候中，DRIVING=行驶中，ARRIVED_DESTINATION=到达目的地，UNPAID=未支付，CANCELLED=已取消
		//   - in.CancelType: 取消类型；DRIVER=司机取消，ADMIN=后台取消，SYSTEM=系统取消
		//   - in.CancelReason: 取消原因
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		UserOrderStatusChanged(ctx context.Context, in *dto.NoticeUserOrderStatusChangedIn) (out *dto.NoticeUserOrderStatusChangedOut, err error)
	}
)

var (
	localNotice INotice
)

func Notice() INotice {
	if localNotice == nil {
		panic("implement not found for interface INotice, forgot register?")
	}
	return localNotice
}

func RegisterNotice(i INotice) {
	localNotice = i
}
