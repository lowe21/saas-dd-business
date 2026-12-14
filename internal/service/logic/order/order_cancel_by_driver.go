package order

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/text/gstr"

	"github.com/lowe21/lxv/pkg/errcode"
	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/do"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// CancelByDriver 司机取消订单
//
// 参数:
//   - ctx: 上下文
//   - in.DriverID: 司机编号
//   - in.OrderID: 订单编号
//   - in.OrderIDSuffix: 订单编号后四位
//   - in.CancelReason: 取消原因
//
// 返回:
//   - out.CancelCountLeft: 剩余取消次数
//   - err: 错误
func (o *Order) CancelByDriver(ctx context.Context, in *dto.OrderCancelByDriverIn) (out *dto.OrderCancelByDriverOut, err error) {
	orderInfoOut, err := service.Order().Info(ctx, &dto.OrderInfoIn{
		OrderID: in.OrderID,
	})
	if err != nil {
		return
	}
	if orderInfoOut.DriverID != in.DriverID {
		err = errcode.New(errcode.ErrNotFound, "订单不存在")
		return
	}

	if _, err = service.Order().CheckCancelByDriver(ctx, &dto.OrderCheckCancelByDriverIn{
		Status: orderInfoOut.Status,
	}); err != nil {
		return
	}

	if gstr.SubStr(in.OrderID, -4) != in.OrderIDSuffix {
		err = errcode.New(errcode.ErrValidationFailed, "订单编号后四位错误")
		return
	}

	now := gtime.Now()
	cancelCountLeft := constant.DriverDailyOrderCancelLimit

	if err = model.Transaction[po.Order](ctx, dao.Order, func(ctx context.Context, _ gdb.TX) (err error) {
		if err = model.UpdateOneOrFail[po.Order](ctx, dao.Order, &do.Order{
			TotalAmount:  0,
			Status:       constant.OrderStatusCancelled,
			CancelType:   constant.IdentityTypeDriver,
			CancelReason: in.CancelReason,
			CancelledAt:  now,
			Version:      model.Increment(dao.Order.Version, 1),
		}, model.WithUK(gdb.Map{
			dao.Order.OrderId: in.OrderID,
		}), model.WithCondition(gdb.Map{
			dao.Order.DriverId: orderInfoOut.DriverID,
			dao.Order.Status:   orderInfoOut.Status,
			dao.Order.Version:  orderInfoOut.Version,
		})); err != nil {
			return
		}

		if err = model.UpdateOneOrFail[po.UserOrderCurrent](ctx, dao.UserOrderCurrent, &do.UserOrderCurrent{
			OrderId: "",
			Version: model.Increment(dao.UserOrderCurrent.Version, 1),
		}, model.WithUK(gdb.Map{
			dao.UserOrderCurrent.UserId: orderInfoOut.UserID,
		}), model.WithCondition(gdb.Map{
			dao.UserOrderCurrent.OrderId: in.OrderID,
		})); err != nil {
			return
		}

		if err = model.UpdateOneOrFail[po.DriverWork](ctx, dao.DriverWork, &do.DriverWork{
			OrderId: "",
			Status:  constant.DriverWorkStatusIdle,
			Version: model.Increment(dao.DriverWork.Version, 1),
		}, model.WithUK(gdb.Map{
			dao.DriverWork.DriverId: in.DriverID,
		}), model.WithCondition(gdb.Map{
			dao.DriverWork.OrderId: in.OrderID,
			dao.DriverWork.Status:  []string{constant.DriverWorkStatusAccepted, constant.DriverWorkStatusGoingOrigin, constant.DriverWorkStatusArrivedOrigin, constant.DriverWorkStatusWaiting},
		})); err != nil {
			return
		}

		if _, err = model.DeleteOne[po.OrderActive](ctx, dao.OrderActive, model.WithUK(gdb.Map{
			dao.OrderActive.OrderId: in.OrderID,
		})); err != nil {
			return
		}

		if err = model.UpdateOneOrFail[po.OrderBilling](ctx, dao.OrderBilling, &do.OrderBilling{
			FeeDetails:  make([]*dto.OrderBillingFeeItem, 0),
			TotalAmount: 0,
			Status:      constant.OrderBillingStatusFinished,
			Version:     model.Increment(dao.OrderBilling.Version, 1),
		}, model.WithUK(gdb.Map{
			dao.OrderBilling.OrderId: in.OrderID,
		})); err != nil {
			return
		}

		if _, err = model.DeleteOne[po.OrderBillingSchedule](ctx, dao.OrderBillingSchedule, model.WithUK(gdb.Map{
			dao.OrderBillingSchedule.OrderId: in.OrderID,
		})); err != nil {
			return
		}

		if _, err = model.Insert[po.OrderLog](ctx, dao.OrderLog, &do.OrderLog{
			OrderId:      in.OrderID,
			OperatorId:   in.DriverID,
			OperatorType: constant.IdentityTypeDriver,
			OperatorName: orderInfoOut.DriverName,
			Content:      "取消订单，原因：" + in.CancelReason,
			CreatedAt:    now,
		}); err != nil {
			return
		}

		if _, err = model.Insert[po.DriverOrderCancel](ctx, dao.DriverOrderCancel, &do.DriverOrderCancel{
			DriverId:    in.DriverID,
			Date:        now,
			CancelCount: 1,
		}, model.WithInvalidateUK(gdb.Map{
			dao.DriverOrderCancel.DriverId: in.DriverID,
			dao.DriverOrderCancel.Date:     now.Format("Y-m-d"),
		}), model.WithDuplicate(gdb.Map{
			dao.DriverOrderCancel.CancelCount: model.Increment(dao.DriverOrderCancel.CancelCount, 1),
			dao.DriverOrderCancel.UpdatedAt:   dao.DriverOrderCancel.UpdatedAt,
		})); err != nil {
			return
		}

		entity, err := model.FindOne[po.DriverOrderCancel](ctx, dao.DriverOrderCancel, model.WithUK(gdb.Map{
			dao.DriverOrderCancel.DriverId: in.DriverID,
			dao.DriverOrderCancel.Date:     now.Format("Y-m-d"),
		}))
		if err != nil {
			return
		}

		cancelCountLeft = constant.DriverDailyOrderCancelLimit - entity.CancelCount
		if cancelCountLeft < 0 {
			// TODO 扣减司机评分
			cancelCountLeft = 0
		}
		return
	}, model.WithTXRetries(1)); err != nil {
		if errcode.Is(err, errcode.ErrOperationFailed) {
			orderInfoOut, err = service.Order().Info(ctx, &dto.OrderInfoIn{
				OrderID: in.OrderID,
			})
			if err == nil {
				switch orderInfoOut.Status {
				case constant.OrderStatusCancelled:
					err = errcode.New(errcode.ErrValidationFailed, "订单已取消")
				default:
					err = errcode.New(errcode.ErrOperationFailed, "取消订单失败")
				}
			}
		}
		return
	}

	if _, svcErr := service.Notice().UserOrderStatusChanged(ctx, &dto.NoticeUserOrderStatusChangedIn{
		UserID:       orderInfoOut.UserID,
		OrderID:      in.OrderID,
		Status:       constant.OrderStatusCancelled,
		CancelType:   constant.IdentityTypeDriver,
		CancelReason: in.CancelReason,
	}); svcErr != nil {
		g.Log().Error(ctx, svcErr)
	}

	return &dto.OrderCancelByDriverOut{
		CancelCountLeft: cancelCountLeft,
	}, nil
}
