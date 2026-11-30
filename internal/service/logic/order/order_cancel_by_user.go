package order

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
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
//   - out.FeeDetails: 费用明细
//   - out.TotalAmount: 总金额；单位：元
//   - out.CancelCountLeft: 剩余取消次数
//   - err: 错误
func (o *Order) CancelByUser(ctx context.Context, in *dto.OrderCancelByUserIn) (out *dto.OrderCancelByUserOut, err error) {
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
	totalAmount := orderBillingInfoOut.TotalAmount
	cancelCountLeft := constant.UserDailyOrderCancelLimit

	if err = model.Transaction[po.Order](ctx, dao.Order, func(ctx context.Context, _ gdb.TX) (err error) {
		orderId := ""
		if totalAmount > 0 {
			orderId = in.OrderID
		}

		if err = model.UpdateOneOrFail[po.UserOrderCurrent](ctx, dao.UserOrderCurrent, &do.UserOrderCurrent{
			OrderId: orderId,
			Version: gdb.Counter{
				Field: dao.UserOrderCurrent.Version,
				Value: 1,
			},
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

		if orderInfoOut.DriverID != "" {
			entity, modErr := model.FindOne[po.DriverWork](ctx, dao.DriverWork, model.WithUK(gdb.Map{
				dao.DriverWork.DriverId: orderInfoOut.DriverID,
			}))
			if modErr != nil {
				err = modErr
				return
			}
			if entity != nil {
				if err = model.UpdateOneOrFail[po.DriverWork](ctx, dao.DriverWork, &do.DriverWork{
					OrderId: "",
					Status:  constant.DriverWorkStatusIdle,
					Version: gdb.Counter{
						Field: dao.DriverWork.Version,
						Value: 1,
					},
				}, model.WithUK(gdb.Map{
					dao.DriverWork.DriverId: orderInfoOut.DriverID,
				}), model.WithCondition(gdb.Map{
					dao.DriverWork.OrderId: in.OrderID,
					dao.DriverWork.Version: entity.Version,
				})); err != nil {
					if errcode.Is(err, errcode.ErrOperationFailed) {
						err = errcode.New(err, "取消订单失败")
					}
					return
				}
			}
		}

		paymentMethod := ""
		status := constant.OrderStatusCancelled
		if totalAmount > 0 {
			paymentMethod = constant.PaymentMethodOnline
			status = constant.OrderStatusUnpaid
		}
		now := gtime.Now()

		if err = model.UpdateOneOrFail[po.Order](ctx, dao.Order, &do.Order{
			PaymentMethod: paymentMethod,
			TotalAmount:   totalAmount,
			Status:        status,
			CancelType:    constant.CancelTypeUser,
			CancelReason:  in.CancelReason,
			CancelledAt:   now,
			Version: gdb.Counter{
				Field: dao.Order.Version,
				Value: 1,
			},
		}, model.WithUK(gdb.Map{
			dao.Order.OrderId: in.OrderID,
		}), model.WithCondition(gdb.Map{
			dao.Order.UserId:   in.UserID,
			dao.Order.DriverId: orderInfoOut.DriverID,
			dao.Order.Status:   orderInfoOut.Status,
			dao.Order.Version:  orderInfoOut.Version,
		})); err != nil {
			if errcode.Is(err, errcode.ErrOperationFailed) {
				err = errcode.New(err, "取消订单失败")
			}
			return
		}

		if status == constant.OrderStatusCancelled {
			if _, err = model.DeleteOne[po.OrderActive](ctx, dao.OrderActive, model.WithUK(gdb.Map{
				dao.OrderActive.OrderId: in.OrderID,
			})); err != nil {
				return
			}
		} else {
			if _, err = model.UpdateOne[po.OrderActive](ctx, dao.OrderActive, &do.OrderActive{
				Status: status,
			}, model.WithUK(gdb.Map{
				dao.OrderActive.OrderId: in.OrderID,
			})); err != nil {
				return
			}
		}

		if orderInfoOut.Status == constant.OrderStatusCreated || orderInfoOut.Status == constant.OrderStatusDispatching {
			if _, err = service.Order().DispatchFinish(ctx, &dto.OrderDispatchFinishIn{
				OrderID: in.OrderID,
			}); err != nil {
				return
			}
		}

		date := now.Format("Y-m-d")

		if _, err = model.Insert[po.UserOrderCancel](ctx, dao.UserOrderCancel, &do.UserOrderCancel{
			UserId:      in.UserID,
			Date:        now,
			CancelCount: 1,
		}, model.WithInvalidateUK(gdb.Map{
			dao.UserOrderCancel.UserId: in.UserID,
			dao.UserOrderCancel.Date:   date,
		}), model.WithDuplicate(gdb.Map{
			dao.UserOrderCancel.CancelCount: gdb.Counter{
				Field: dao.UserOrderCancel.CancelCount,
				Value: 1,
			},
			dao.UserOrderCancel.UpdatedAt: dao.UserOrderCancel.UpdatedAt,
		})); err != nil {
			return
		}

		entity, err := model.FindOne[po.UserOrderCancel](ctx, dao.UserOrderCancel, model.WithUK(gdb.Map{
			dao.UserOrderCancel.UserId: in.UserID,
			dao.UserOrderCancel.Date:   date,
		}))
		if err != nil {
			return
		}
		cancelCountLeft = max(constant.UserDailyOrderCancelLimit-entity.CancelCount, 0)
		return
	}, model.WithTXRetries(1)); err != nil {
		return
	}

	if orderInfoOut.DriverID != "" {
		if _, svcErr := service.Notice().DriverOrderStatusChanged(ctx, &dto.NoticeDriverOrderStatusChangedIn{
			DriverID:     orderInfoOut.DriverID,
			OrderID:      in.OrderID,
			Status:       constant.OrderStatusCancelled,
			CancelType:   constant.CancelTypeUser,
			CancelReason: in.CancelReason,
		}); svcErr != nil {
			g.Log().Error(ctx, svcErr)
		}
	}

	return &dto.OrderCancelByUserOut{
		FeeDetails:      feeDetails,
		TotalAmount:     totalAmount,
		CancelCountLeft: cancelCountLeft,
	}, nil
}
