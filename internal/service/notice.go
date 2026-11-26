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
