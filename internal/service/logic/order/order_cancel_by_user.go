package order

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/gtime"

	"github.com/lowe21/lxv/pkg/errcode"
	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/do"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// CancelByUser 用户取消订单
//
// 参数:
//   - ctx: 上下文
//   - in.UserID: 用户编号
//   - in.OrderID: 订单编号
//   - in.CancelReason: 取消原因
//
// 返回:
//   - out.CancelCountLeft: 剩余取消次数
//   - out.FeeDetails: 费用明细
//   - out.TotalAmount: 总金额；单位：元
//   - err: 错误
func (o *Order) CancelByUser(ctx context.Context, in *dto.OrderCancelByUserIn) (out *dto.OrderCancelByUserOut, err error) {
	now := gtime.Now()
	date := now.Format("Y-m-d")

	orderCancelInfoOut, err := service.Order().CancelInfoByUser(ctx, &dto.OrderCancelInfoByUserIn{
		UserID:  in.UserID,
		OrderID: in.OrderID,
		Date:    date,
	})
	if err != nil {
		return
	}

	if err = model.Transaction[po.Order](ctx, dao.Order, func(ctx context.Context, _ gdb.TX) (err error) {
		paymentMethod := ""
		status := constant.OrderStatusCancelled
		if orderCancelInfoOut.TotalAmount > 0 {
			paymentMethod = constant.PaymentMethodOnline
			status = constant.OrderStatusUnpaid
		}

		if err = model.UpdateOneOrFail[po.Order](ctx, dao.Order, &do.Order{
			PaymentMethod: paymentMethod,
			TotalAmount:   orderCancelInfoOut.TotalAmount,
			Status:        status,
			CancelType:    constant.CancelTypeUser,
			CancelReason:  in.CancelReason,
			CancelledAt:   now,
		}, model.WithUK(gdb.Map{
			dao.Order.OrderId: in.OrderID,
		}), model.WithCondition(gdb.Map{
			dao.Order.UserId: in.UserID,
			dao.Order.Status: []string{constant.OrderStatusCreated, constant.OrderStatusDispatching, constant.OrderStatusAccepted, constant.OrderStatusReadied, constant.OrderStatusWaiting},
		})); err != nil {
			if errcode.Is(err, errcode.ErrOperationFailed) {
				err = errcode.New(err, "取消订单失败")
			}
			return
		}

		if status == constant.OrderStatusCancelled {
			if err = model.UpdateOneOrFail[po.UserOrderCurrent](ctx, dao.UserOrderCurrent, &do.UserOrderCurrent{
				OrderId: "",
			}, model.WithUK(gdb.Map{
				dao.UserOrderCurrent.UserId: in.UserID,
			}), model.WithCondition(gdb.Map{
				dao.UserOrderCurrent.OrderId: in.OrderID,
			})); err != nil {
				if errcode.Is(err, errcode.ErrOperationFailed) {
					err = errcode.New(err, "取消订单失败")
				}
				return
			}
		}

		if _, err = model.Insert[po.UserOrderCancel](ctx, dao.UserOrderCancel, &do.UserOrderCancel{
			UserId: in.UserID,
			Date:   now,
		}, model.WithInvalidateUK(gdb.Map{
			dao.UserOrderCancel.UserId: in.UserID,
			dao.UserOrderCancel.Date:   date,
		}), model.WithDuplicate(gdb.Map{
			dao.UserOrderCancel.CancelCount: gdb.Raw(dao.UserOrderCancel.CancelCount),
			dao.UserOrderCancel.UpdatedAt:   dao.UserOrderCancel.UpdatedAt,
		})); err != nil {
			return
		}

		if err = model.UpdateOneOrFail[po.UserOrderCancel](ctx, dao.UserOrderCancel, &do.UserOrderCancel{
			CancelCount: gdb.Counter{
				Field: dao.UserOrderCancel.CancelCount,
				Value: 1,
			},
		}, model.WithUK(gdb.Map{
			dao.UserOrderCancel.UserId: in.UserID,
			dao.UserOrderCancel.Date:   date,
		})); err != nil {
			if errcode.Is(err, errcode.ErrOperationFailed) {
				err = errcode.New(err, "取消订单失败")
			}
			return
		}
		return
	}); err != nil {
		return
	}

	return &dto.OrderCancelByUserOut{
		CancelCountLeft: max(orderCancelInfoOut.CancelCountLeft-1, 0),
		FeeDetails:      orderCancelInfoOut.FeeDetails,
		TotalAmount:     orderCancelInfoOut.TotalAmount,
	}, nil
}
