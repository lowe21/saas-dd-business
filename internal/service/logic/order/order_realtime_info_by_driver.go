package order

import (
	"context"

	"saas-dd-business/internal/constant"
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
//   - out.ModeName: 模式名称
//   - out.DirectionPolicy: 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
//   - out.IsUploadAroundPhoto: 是否上传车辆四周照片
//   - out.IsUploadPlatePhoto: 是否上传车牌照片
//   - out.IsUploadVinPhoto: 是否上传车架号照片
//   - out.IsUploadDashboardPhoto: 是否上传仪表照片
//   - out.IsUploadInteriorPhoto: 是否上传内饰照片
//   - out.IsUploadTrunkPhoto: 是否上传后备箱照片
//   - out.TotalAmount: 总金额；单位：元
//   - out.Status: 状态；ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=到达出发地，WAITING=等候中，DRIVING=行驶中，ARRIVED_DESTINATION=到达目的地，UNPAID=未支付，PAID=已支付，CANCELLED=已取消
//   - err: 错误
func (o *Order) RealTimeInfoByDriver(ctx context.Context, in *dto.OrderRealtimeInfoByDriverIn) (out *dto.OrderRealtimeInfoByDriverOut, err error) {
	orderInfoOut, err := service.Order().InfoByDriver(ctx, &dto.OrderInfoByDriverIn{
		DriverID: in.DriverID,
		OrderID:  in.OrderID,
	})
	if err != nil {
		return
	}

	orderModeInfoOut, err := service.Order().ModeInfoOrNil(ctx, &dto.OrderModeInfoIn{
		ModeID: orderInfoOut.ModeID,
	})
	if err != nil {
		return
	}
	if orderModeInfoOut == nil {
		orderModeInfoOut = &dto.OrderModeInfoOut{
			DirectionPolicy: constant.DirectionPolicyDefault,
		}
	}

	orderBillingInfoOut, err := service.Order().BillingInfo(ctx, &dto.OrderBillingInfoIn{
		OrderID: in.OrderID,
	})
	if err != nil {
		return
	}

	return &dto.OrderRealtimeInfoByDriverOut{
		OriginAddress:          orderInfoOut.OriginAddress,
		OriginLongitude:        orderInfoOut.OriginLongitude,
		OriginLatitude:         orderInfoOut.OriginLatitude,
		DestinationAddress:     orderInfoOut.DestinationAddress,
		DestinationLongitude:   orderInfoOut.DestinationLongitude,
		DestinationLatitude:    orderInfoOut.DestinationLatitude,
		ModeName:               orderModeInfoOut.ModeName,
		DirectionPolicy:        orderModeInfoOut.DirectionPolicy,
		IsUploadAroundPhoto:    orderModeInfoOut.IsUploadAroundPhoto,
		IsUploadPlatePhoto:     orderModeInfoOut.IsUploadPlatePhoto,
		IsUploadVinPhoto:       orderModeInfoOut.IsUploadVinPhoto,
		IsUploadDashboardPhoto: orderModeInfoOut.IsUploadDashboardPhoto,
		IsUploadInteriorPhoto:  orderModeInfoOut.IsUploadInteriorPhoto,
		IsUploadTrunkPhoto:     orderModeInfoOut.IsUploadTrunkPhoto,
		TotalAmount:            orderBillingInfoOut.TotalAmount,
		Status:                 orderInfoOut.Status,
	}, nil
}
