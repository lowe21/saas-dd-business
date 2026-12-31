package order

import (
	"context"

	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
	"saas-dd-business/util"
)

// BillingInfoByDriver 订单计费信息
//
// 参数:
//   - ctx: 上下文
//   - in.DriverID: 司机编号
//   - in.OrderID: 订单编号
//
// 返回:
//   - out.DrivingMileage: 行驶里程；单位：公里
//   - out.DrivingDuration: 行驶时长；单位：分钟
//   - out.WaitingDuration: 等候时长；单位：分钟
//   - out.FeeDetails: 费用明细
//   - out.TotalAmount: 总金额；单位：元
//   - err: 错误
func (o *Order) BillingInfoByDriver(ctx context.Context, in *dto.OrderBillingInfoByDriverIn) (out *dto.OrderBillingInfoByDriverOut, err error) {
	if _, err = service.Order().InfoByDriver(ctx, &dto.OrderInfoByDriverIn{
		DriverID: in.DriverID,
		OrderID:  in.OrderID,
	}); err != nil {
		return
	}

	orderBillingInfoOut, err := service.Order().BillingInfo(ctx, &dto.OrderBillingInfoIn{
		OrderID: in.OrderID,
	})
	if err != nil {
		return
	}

	return &dto.OrderBillingInfoByDriverOut{
		DrivingMileage:  util.MetersToKilometers(orderBillingInfoOut.DrivingMileage),
		DrivingDuration: util.SecondsToMinutes(orderBillingInfoOut.DrivingDuration),
		WaitingDuration: util.SecondsToMinutes(orderBillingInfoOut.WaitingDuration),
		FeeDetails:      orderBillingInfoOut.FeeDetails,
		TotalAmount:     orderBillingInfoOut.TotalAmount,
	}, nil
}
