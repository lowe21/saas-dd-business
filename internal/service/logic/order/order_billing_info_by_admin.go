package order

import (
	"context"

	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
	"saas-dd-business/util"
)

// BillingInfoByAdmin 订单计费信息
//
// 参数:
//   - ctx: 上下文
//   - in.OrderID: 订单编号
//
// 返回:
//   - out.DrivingMileage: 行驶里程；单位：公里
//   - out.DrivingDuration: 行驶时长；单位：分钟
//   - out.WaitingDuration: 等候时长；单位：分钟
//   - out.FeeDetails: 费用明细
//   - out.TotalAmount: 总金额；单位：元
//   - out.Status: 状态；NOT_STARTED=未计费，IN_PROGRESS=计费中，FINISHED=计费结束
//   - err: 错误
func (o *Order) BillingInfoByAdmin(ctx context.Context, in *dto.OrderBillingInfoByAdminIn) (out *dto.OrderBillingInfoByAdminOut, err error) {
	if _, err = service.Order().InfoByAdmin(ctx, &dto.OrderInfoByAdminIn{
		OrderID: in.OrderID,
	}); err != nil {
		return
	}

	orderBillingInfoOut, err := service.Order().BillingInfo(ctx, &dto.OrderBillingInfoIn{
		OrderID: in.OrderID,
	})
	if err != nil {
		return
	}

	return &dto.OrderBillingInfoByAdminOut{
		DrivingMileage:  util.MetersToKilometers(orderBillingInfoOut.DrivingMileage),
		DrivingDuration: util.SecondsToMinutes(orderBillingInfoOut.DrivingDuration),
		WaitingDuration: util.SecondsToMinutes(orderBillingInfoOut.WaitingDuration),
		FeeDetails:      orderBillingInfoOut.FeeDetails,
		TotalAmount:     orderBillingInfoOut.TotalAmount,
		Status:          orderBillingInfoOut.Status,
	}, nil
}
