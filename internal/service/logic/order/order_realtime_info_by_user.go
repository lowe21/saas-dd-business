package order

import (
	"context"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// RealTimeInfoByUser 用户订单实时信息
//
// 参数:
//   - ctx: 上下文
//   - in.UserID: 用户编号
//   - in.OrderID: 订单编号
//
// 返回:
//   - out.OriginAddress: 出发地
//   - out.OriginLongitude: 出发地经度
//   - out.OriginLatitude: 出发地纬度
//   - out.DestinationAddress: 目的地
//   - out.DestinationLongitude: 目的地经度
//   - out.DestinationLatitude: 目的地纬度
//   - out.FeeDetails: 费用明细
//   - out.TotalAmount: 总金额；单位：元
//   - out.Status: 状态；CREATED=已下单，DISPATCHING=派单中，ACCEPTED=已接单，READIED=已就位，WAITING=等候中，DRIVING=行驶中，WAITING_MIDWAY=中途等候，ARRIVED=已到达，UNPAID=未支付，PAID=已支付，CANCELLED=已取消
//   - out.DriverInfo: 司机信息
//   - out.DriverLocation: 司机定位
//   - err: 错误
func (o *Order) RealTimeInfoByUser(ctx context.Context, in *dto.OrderRealtimeInfoByUserIn) (out *dto.OrderRealtimeInfoByUserOut, err error) {
	orderInfoOut, err := service.Order().InfoByUser(ctx, &dto.OrderInfoByUserIn{
		UserID:  in.UserID,
		OrderID: in.OrderID,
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

	feeDetails := make([]*dto.OrderRealtimeFeeItem, len(orderBillingInfoOut.FeeDetails))
	for i, feeItem := range orderBillingInfoOut.FeeDetails {
		feeDetails[i] = &dto.OrderRealtimeFeeItem{
			FeeCode:     feeItem.FeeCode,
			FeeName:     feeItem.FeeName,
			FeeDescribe: feeItem.FeeDescribe,
			FeeAmount:   feeItem.FeeAmount,
		}
	}

	driverInfo := (*dto.OrderDriverInfo)(nil)
	driverLocation := (*dto.OrderDriverLocation)(nil)

	if orderInfoOut.DriverID != "" {
		driverInfoOut, svcErr := service.Driver().InfoOrNil(ctx, &dto.DriverInfoIn{
			DriverID: orderInfoOut.DriverID,
		})
		if svcErr != nil {
			err = svcErr
			return
		}
		if driverInfoOut != nil {
			driverInfo = &dto.OrderDriverInfo{
				DriverID:     orderInfoOut.DriverID,
				PhoneNumber:  driverInfoOut.PhoneNumber,
				Name:         driverInfoOut.Name,
				Rate:         driverInfoOut.Rate,
				ServiceCount: driverInfoOut.ServiceCount,
			}

			switch orderInfoOut.Status {
			case constant.OrderStatusAccepted, constant.OrderStatusReadied, constant.OrderStatusWaiting, constant.OrderStatusDriving, constant.OrderStatusWaitingMidway, constant.OrderStatusArrived:
				driverGetLocationOut, svcErr := service.Driver().GetLocationOrNil(ctx, &dto.DriverGetLocationIn{
					DriverID: orderInfoOut.DriverID,
				})
				if svcErr != nil {
					err = svcErr
					return
				}
				if driverGetLocationOut != nil {
					driverLocation = &dto.OrderDriverLocation{
						Longitude: driverGetLocationOut.Longitude,
						Latitude:  driverGetLocationOut.Latitude,
					}
				}
			}
		}
	}

	return &dto.OrderRealtimeInfoByUserOut{
		OriginAddress:        orderInfoOut.OriginAddress,
		OriginLongitude:      orderInfoOut.OriginLongitude,
		OriginLatitude:       orderInfoOut.OriginLatitude,
		DestinationAddress:   orderInfoOut.DestinationAddress,
		DestinationLongitude: orderInfoOut.DestinationLongitude,
		DestinationLatitude:  orderInfoOut.DestinationLatitude,
		FeeDetails:           feeDetails,
		TotalAmount:          orderBillingInfoOut.TotalAmount,
		Status:               orderInfoOut.Status,
		DriverInfo:           driverInfo,
		DriverLocation:       driverLocation,
	}, nil
}
