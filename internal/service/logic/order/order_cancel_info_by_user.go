package order

import (
	"context"

	"github.com/gogf/gf/v2/os/gtime"

	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// CancelInfoByUser 用户订单取消信息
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
	now := gtime.Now()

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

	orderBillingInfoOut, err := service.Order().BillingInfo(ctx, &dto.OrderBillingInfoIn{
		OrderID: in.OrderID,
	})
	if err != nil {
		return
	}

	feeDetails := make([]*dto.OrderCancelFeeItem, len(orderBillingInfoOut.FeeDetails))
	for i, feeItem := range orderBillingInfoOut.FeeDetails {
		feeDetails[i] = &dto.OrderCancelFeeItem{
			FeeCode:     feeItem.FeeCode,
			FeeName:     feeItem.FeeName,
			FeeDescribe: feeItem.FeeDescribe,
			FeeAmount:   feeItem.FeeAmount,
		}
	}

	userOrderCancelOut, err := service.User().OrderCancel(ctx, &dto.UserOrderCancelIn{
		UserID: in.UserID,
		Date:   now.Format("Y-m-d"),
	})
	if err != nil {
		return
	}

	return &dto.OrderCancelInfoByUserOut{
		FeeDetails:      feeDetails,
		TotalAmount:     orderBillingInfoOut.TotalAmount,
		CancelCountLeft: userOrderCancelOut.CancelCountLeft,
	}, nil
}
