package order

import (
	"context"

	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// InfoByAdmin 管理员订单信息
//
// 参数:
//   - ctx: 上下文
//   - in.OrderID: 订单编号
//
// 返回:
//   - out.OrderType: 订单类型；MYSELF=给自己叫，FRIEND=帮朋友叫
//   - out.OrderSource: 订单来源；USER=用户下单，DRIVER=司机下单，ADMIN=后台下单，CHANNEL=渠道订单
//   - out.RegionName: 区域名称
//   - out.OrdererPhoneNumber: 下单人手机号码
//   - out.OrdererName: 下单人名称
//   - out.PassengerPhoneNumber: 乘车人手机号码
//   - out.PassengerName: 乘车人名称
//   - out.OriginAddress: 出发地
//   - out.OriginLongitude: 出发地经度
//   - out.OriginLatitude: 出发地纬度
//   - out.DestinationAddress: 目的地
//   - out.DestinationLongitude: 目的地经度
//   - out.DestinationLatitude: 目的地纬度
//   - out.EndAddress: 结束地
//   - out.EndLongitude: 结束地经度
//   - out.EndLatitude: 结束地纬度
//   - out.EstimateID: 预估编号
//   - out.ModeName: 模式名称
//   - out.DispatchPolicy: 派单策略；SYSTEM=系统派单，MIXED=混合派单，GRAB=抢单
//   - out.DriverPhoneNumber: 司机手机号码
//   - out.DriverName: 司机名称
//   - out.PaymentType: 支付类型；ORDERER=下单人支付，PASSENGER=乘车人支付
//   - out.PaymentMethod: 支付方式；ONLINE=线上支付，OFFLINE=线下支付
//   - out.PaymentAmount: 支付金额；单位：元
//   - out.OrderAmount: 订单金额；单位：元
//   - out.TotalAmount: 总金额；单位：元
//   - out.IsEvaluate: 是否已评价
//   - out.IsInvoice: 是否已开票
//   - out.Status: 状态；CREATED=已下单，DISPATCHING=派单中，ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=到达出发地，WAITING=等候中，DRIVING=行驶中，ARRIVED_DESTINATION=到达目的地，UNPAID=未支付，PAID=已支付，CANCELLED=已取消
//   - out.CancelType: 取消类型；USER=用户取消，DRIVER=司机取消，ADMIN=后台取消，SYSTEM=系统取消
//   - out.CancelReason: 取消原因
//   - out.DispatchingAt: 派单时间
//   - out.AcceptedAt: 接单时间
//   - out.GoingOriginAt: 前往出发地时间
//   - out.ArrivedOriginAt: 到达出发地时间
//   - out.WaitingAt: 等候时间
//   - out.DrivingAt: 行驶时间
//   - out.ArrivedDestinationAt: 到达目的地时间
//   - out.PaidAt: 支付时间
//   - out.CancelledAt: 取消时间
//   - out.CreatedAt: 创建时间
//   - err: 错误
func (o *Order) InfoByAdmin(ctx context.Context, in *dto.OrderInfoByAdminIn) (out *dto.OrderInfoByAdminOut, err error) {
	orderInfoOut, err := service.Order().Info(ctx, &dto.OrderInfoIn{
		OrderID: in.OrderID,
	})
	if err != nil {
		return
	}

	regionInfoOut, err := service.Region().InfoOrNil(ctx, &dto.RegionInfoIn{
		RegionID: orderInfoOut.RegionID,
	})
	if err != nil {
		return
	}
	if regionInfoOut == nil {
		regionInfoOut = &dto.RegionInfoOut{}
	}

	orderModeInfoOut, err := service.Order().ModeInfoOrNil(ctx, &dto.OrderModeInfoIn{
		ModeID: orderInfoOut.ModeID,
	})
	if err != nil {
		return
	}
	if orderModeInfoOut == nil {
		orderModeInfoOut = &dto.OrderModeInfoOut{}
	}

	return &dto.OrderInfoByAdminOut{
		OrderType:            orderInfoOut.OrderType,
		OrderSource:          orderInfoOut.OrderSource,
		RegionName:           regionInfoOut.RegionName,
		OrdererPhoneNumber:   orderInfoOut.OrdererPhoneNumber,
		OrdererName:          orderInfoOut.OrdererName,
		PassengerPhoneNumber: orderInfoOut.PassengerPhoneNumber,
		PassengerName:        orderInfoOut.PassengerName,
		OriginAddress:        orderInfoOut.OriginAddress,
		OriginLongitude:      orderInfoOut.OriginLongitude,
		OriginLatitude:       orderInfoOut.OriginLatitude,
		DestinationAddress:   orderInfoOut.DestinationAddress,
		DestinationLongitude: orderInfoOut.DestinationLongitude,
		DestinationLatitude:  orderInfoOut.DestinationLatitude,
		EndAddress:           orderInfoOut.EndAddress,
		EndLongitude:         orderInfoOut.EndLongitude,
		EndLatitude:          orderInfoOut.EndLatitude,
		EstimateID:           orderInfoOut.EstimateID,
		ModeName:             orderModeInfoOut.ModeName,
		DispatchPolicy:       orderInfoOut.DispatchPolicy,
		DriverPhoneNumber:    orderInfoOut.DriverPhoneNumber,
		DriverName:           orderInfoOut.DriverName,
		PaymentType:          orderInfoOut.PaymentType,
		PaymentMethod:        orderInfoOut.PaymentMethod,
		PaymentAmount:        orderInfoOut.PaymentAmount,
		OrderAmount:          orderInfoOut.OrderAmount,
		TotalAmount:          orderInfoOut.TotalAmount,
		IsEvaluate:           orderInfoOut.IsEvaluate,
		IsInvoice:            orderInfoOut.IsInvoice,
		Status:               orderInfoOut.Status,
		CancelType:           orderInfoOut.CancelType,
		CancelReason:         orderInfoOut.CancelReason,
		DispatchingAt:        orderInfoOut.DispatchingAt,
		AcceptedAt:           orderInfoOut.AcceptedAt,
		GoingOriginAt:        orderInfoOut.GoingOriginAt,
		ArrivedOriginAt:      orderInfoOut.ArrivedOriginAt,
		WaitingAt:            orderInfoOut.WaitingAt,
		DrivingAt:            orderInfoOut.DrivingAt,
		ArrivedDestinationAt: orderInfoOut.ArrivedDestinationAt,
		PaidAt:               orderInfoOut.PaidAt,
		CancelledAt:          orderInfoOut.CancelledAt,
		CreatedAt:            orderInfoOut.CreatedAt,
	}, nil
}
