package order

import (
	"context"

	"github.com/lowe21/lxv/pkg/errcode"

	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// CancelInfoByUser 用户订单取消信息
//
// 参数:
//   - ctx: 上下文
//   - in.UserID: 用户编号
//   - in.OrderID: 订单编号
//   - in.Date: 日期
//
// 返回:
//   - out.CancelCountLeft: 剩余取消次数
//   - out.FeeDetails: 费用明细
//   - out.TotalAmount: 总金额；单位：元
//   - err: 错误
func (o *Order) CancelInfoByUser(ctx context.Context, in *dto.OrderCancelInfoByUserIn) (out *dto.OrderCancelInfoByUserOut, err error) {
	orderInfoOut, err := service.Order().Info(ctx, &dto.OrderInfoIn{
		OrderID: in.OrderID,
	})
	if err != nil {
		return
	}
	if orderInfoOut.UserID != in.UserID {
		err = errcode.New(errcode.ErrValidationFailed, "订单不存在")
		return
	}

	if _, err = service.Order().CheckCancel(ctx, &dto.OrderCheckCancelIn{
		Status: orderInfoOut.Status,
	}); err != nil {
		return
	}

	userOrderCancelOut, err := service.User().OrderCancel(ctx, &dto.UserOrderCancelIn{
		UserID: in.UserID,
		Date:   in.Date,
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

	feeDetails := make([]*dto.OrderCancelFeeItem, len(orderBillingInfoOut.FeeDetails))
	for i, feeItem := range orderBillingInfoOut.FeeDetails {
		feeDetails[i] = &dto.OrderCancelFeeItem{
			FeeCode:     feeItem.FeeCode,
			FeeName:     feeItem.FeeName,
			FeeDescribe: feeItem.FeeDescribe,
			FeeAmount:   feeItem.FeeAmount,
		}
	}

	return &dto.OrderCancelInfoByUserOut{
		CancelCountLeft: userOrderCancelOut.CancelCountLeft,
		FeeDetails:      feeDetails,
		TotalAmount:     orderBillingInfoOut.TotalAmount,
	}, nil
}
