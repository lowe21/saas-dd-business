package order

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"

	"github.com/lowe21/lxv/pkg/errcode"
	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// CancelInfoByUser 用户取消订单信息
//
// 参数:
//   - ctx: 上下文
//   - in.UserID: 用户编号
//   - in.OrderID: 订单编号
//   - in.Date: 日期
//
// 返回:
//   - out.CancelCount: 今日剩余取消次数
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

	userOrderCancelEntity, err := model.FindOne[po.UserOrderCancel](ctx, dao.UserOrderCancel, model.WithUK(gdb.Map{
		dao.UserOrderCancel.UserId: in.UserID,
		dao.UserOrderCancel.Date:   in.Date,
	}))
	if err != nil {
		return
	}

	cancelCount := constant.UserDailyOrderCancelLimit
	if userOrderCancelEntity != nil {
		cancelCount -= userOrderCancelEntity.CancelCount
		if cancelCount < 0 {
			cancelCount = 0
		}
	}

	orderBillingInfoOut, err := service.Order().BillingInfo(ctx, &dto.OrderBillingInfoIn{
		OrderID: in.OrderID,
	})
	if err != nil {
		return
	}

	feeDetails := make([]*dto.OrderCancelFeeItem, len(orderBillingInfoOut.FeeDetails))
	for index, feeItem := range orderBillingInfoOut.FeeDetails {
		feeDetails[index] = &dto.OrderCancelFeeItem{
			FeeCode:     feeItem.FeeCode,
			FeeName:     feeItem.FeeName,
			FeeDescribe: feeItem.FeeDescribe,
			FeeAmount:   feeItem.FeeAmount,
		}
	}

	return &dto.OrderCancelInfoByUserOut{
		CancelCount: cancelCount,
		FeeDetails:  feeDetails,
		TotalAmount: orderBillingInfoOut.TotalAmount,
	}, nil
}
