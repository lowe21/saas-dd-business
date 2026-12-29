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
	IMQ interface {
		// DLX 死信消息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.ExchangeName: 交换机
		//   - in.RoutingKey: 路由
		//   - in.Message: 消息
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		DLX(ctx context.Context, in *dto.MqDLXIn) (out *dto.MqDLXOut, err error)
		// OrderBilling 订单计费消息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.OrderID: 订单编号
		//   - in.Delay: 延迟；单位：毫秒
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		OrderBilling(ctx context.Context, in *dto.MQOrderBillingIn) (out *dto.MQOrderBillingOut, err error)
		// OrderCancel 取消订单消息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.OrderID: 订单编号
		//   - in.CancelReason: 取消原因
		//   - in.Version: 版本
		//   - in.Delay: 延迟；单位：毫秒
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		OrderCancel(ctx context.Context, in *dto.MQOrderCancelIn) (out *dto.MQOrderCancelOut, err error)
		// OrderDispatch 派单消息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.OrderID: 订单编号
		//   - in.DispatchPolicy: 派单策略；SYSTEM=系统派单，MIXED=混合派单，GRAB=抢单
		//   - in.Version: 版本
		//   - in.Delay: 延迟；单位：毫秒
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		OrderDispatch(ctx context.Context, in *dto.MQOrderDispatchIn) (out *dto.MQOrderDispatchOut, err error)
		// SMSSend 发送短信消息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.PhoneNumber: 手机号码
		//   - in.TemplateID: 模板编号
		//   - in.TemplateContent: 模板内容
		//   - in.Delay: 延迟；单位：毫秒
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		SMSSend(ctx context.Context, in *dto.MQSMSSendIn) (out *dto.MQSMSSendOut, err error)
	}
)

var (
	localMQ IMQ
)

func MQ() IMQ {
	if localMQ == nil {
		panic("implement not found for interface IMQ, forgot register?")
	}
	return localMQ
}

func RegisterMQ(i IMQ) {
	localMQ = i
}
