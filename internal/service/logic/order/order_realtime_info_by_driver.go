package order

import (
	"context"

	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// RealTimeInfoByDriver 司机订单实时信息
//
// 参数:
//   - ctx: 上下文
//   - in.DriverID: 司机编号
//   - in.OrderID: 订单编号
//
// 返回:
//   - out.OriginAddress: 出发地
//   - out.OriginLongitude: 出发地经度
//   - out.OriginLatitude: 出发地纬度
//   - out.DestinationAddress: 目的地
//   - out.DestinationLongitude: 目的地经度
//   - out.DestinationLatitude: 目的地纬度
//   - out.TotalAmount: 总金额；单位：元
//   - out.Status: 状态；ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=已到达出发地，WAITING=等候中，DRIVING=行驶中，WAITING_MIDWAY=中途等候，ARRIVED_DESTINATION=已到达目的地，UNPAID=未支付，PAID=已支付，CANCELLED=已取消
//   - err: 错误
func (o *Order) RealTimeInfoByDriver(ctx context.Context, in *dto.OrderRealtimeInfoByDriverIn) (out *dto.OrderRealtimeInfoByDriverOut, err error) {
	orderInfoOut, err := service.Order().InfoByDriver(ctx, &dto.OrderInfoByDriverIn{
		DriverID: in.DriverID,
		OrderID:  in.OrderID,
	})
	if err != nil {
		return
	}

	orderBillingInfoOut, err := service.Order().BillingInfo(ctx, &dto.OrderBillingInfoIn{
		OrderID: in.OrderID,
	})
	if err != nil {
		return
	}

	return &dto.OrderRealtimeInfoByDriverOut{
		OriginAddress:        orderInfoOut.OriginAddress,
		OriginLongitude:      orderInfoOut.OriginLongitude,
		OriginLatitude:       orderInfoOut.OriginLatitude,
		DestinationAddress:   orderInfoOut.DestinationAddress,
		DestinationLongitude: orderInfoOut.DestinationLongitude,
		DestinationLatitude:  orderInfoOut.DestinationLatitude,
		TotalAmount:          orderBillingInfoOut.TotalAmount,
		Status:               orderInfoOut.Status,
	}, nil
}
