package order

import (
	"context"

	"github.com/gogf/gf/v2/os/gtime"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// CancelInfoByUser 用户取消订单信息
//
// 参数:
//   - ctx: 上下文
//   - in.UserID: 用户编号
//   - in.OrderID: 订单编号
//
// 返回:
//   - out.FeeDetails: 费用明细
//   - out.TotalAmount: 总金额；单位：元
//   - out.CancelCountLeft: 剩余取消次数
//   - err: 错误
func (o *Order) CancelInfoByUser(ctx context.Context, in *dto.OrderCancelInfoByUserIn) (out *dto.OrderCancelInfoByUserOut, err error) {
	orderInfoOut, err := service.Order().InfoByUser(ctx, &dto.OrderInfoByUserIn{
		UserID:  in.UserID,
		OrderID: in.OrderID,
	})
	if err != nil {
		return
	}

	if _, err = service.Order().CheckCancelByUser(ctx, &dto.OrderCheckCancelByUserIn{
		Status: orderInfoOut.Status,
	}); err != nil {
		return
	}

	orderBillingCalculateOut := &dto.OrderBillingCalculateOut{}
	if orderInfoOut.Status != constant.OrderStatusCreated && orderInfoOut.Status != constant.OrderStatusDispatching {
		orderBillingCalculateOut, err = service.Order().BillingCalculate(ctx, &dto.OrderBillingCalculateIn{
			OrderID: in.OrderID,
			Now:     gtime.Now(),
		})
		if err != nil {
			return
		}
	}

	feeDetails := make([]*dto.OrderCancelFeeItem, len(orderBillingCalculateOut.FeeDetails))
	for i, feeItem := range orderBillingCalculateOut.FeeDetails {
		feeDetails[i] = &dto.OrderCancelFeeItem{
			FeeCode:     feeItem.FeeCode,
			FeeName:     feeItem.FeeName,
			FeeDescribe: feeItem.FeeDescribe,
			FeeAmount:   feeItem.FeeAmount,
		}
	}

	userOrderCancelOut, err := service.User().OrderCancel(ctx, &dto.UserOrderCancelIn{
		UserID: in.UserID,
		Date:   gtime.Date(),
	})
	if err != nil {
		return
	}

	return &dto.OrderCancelInfoByUserOut{
		FeeDetails:      feeDetails,
		TotalAmount:     orderBillingCalculateOut.TotalAmount,
		CancelCountLeft: userOrderCancelOut.CancelCountLeft,
	}, nil
}
