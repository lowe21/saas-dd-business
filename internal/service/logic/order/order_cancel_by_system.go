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

// CancelBySystem 系统取消订单
//
// 参数:
//   - ctx: 上下文
//   - in.OrderID: 订单编号
//   - in.CancelReason: 取消原因
//
// 返回:
//   - out: 无
//   - err: 错误
func (o *Order) CancelBySystem(ctx context.Context, in *dto.OrderCancelBySystemIn) (out *dto.OrderCancelBySystemOut, err error) {
	defer func() {
		if err == nil && out == nil {
			out = &dto.OrderCancelBySystemOut{}
		}
	}()

	now := gtime.Now()

	orderDispatchScheduleInfoOut, err := service.Order().DispatchScheduleInfoOrNil(ctx, &dto.OrderDispatchScheduleInfoIn{
		OrderID: in.OrderID,
	})
	if err != nil || orderDispatchScheduleInfoOut == nil {
		return
	}
	if orderDispatchScheduleInfoOut.DeadlineAt.After(now) || orderDispatchScheduleInfoOut.Version != in.Version {
		return
	}

	orderInfoOut, err := service.Order().InfoOrNil(ctx, &dto.OrderInfoIn{
		OrderID: in.OrderID,
	})
	if err != nil || orderInfoOut == nil {
		return
	}
	if orderInfoOut.Status != constant.OrderStatusCreated && orderInfoOut.Status != constant.OrderStatusDispatching {
		return
	}

	if err = model.Transaction[po.Order](ctx, dao.Order, func(ctx context.Context, _ gdb.TX) (err error) {
		if err = model.UpdateOneOrFail[po.Order](ctx, dao.Order, &do.Order{
			Status:       constant.OrderStatusCancelled,
			CancelType:   constant.IdentityTypeSystem,
			CancelReason: in.CancelReason,
			CancelledAt:  now,
			Version:      model.Increment(dao.Order.Version, 1),
		}, model.WithUK(gdb.Map{
			dao.Order.OrderId: in.OrderID,
		}), model.WithCondition(gdb.Map{
			dao.Order.Status:  orderInfoOut.Status,
			dao.Order.Version: orderInfoOut.Version,
		})); err != nil {
			return
		}

		if _, err = model.Insert[po.OrderLog](ctx, dao.OrderLog, &do.OrderLog{
			OrderId:      in.OrderID,
			OperatorType: constant.IdentityTypeSystem,
			OperatorName: "系统",
			Content:      "取消订单，原因：" + in.CancelReason,
			CreatedAt:    now,
		}); err != nil {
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

		_, err = service.Order().DispatchFinish(ctx, &dto.OrderDispatchFinishIn{
			OrderID: in.OrderID,
		})
		return
	}, model.WithTXRetries(1)); err != nil {
		if errcode.Is(err, errcode.ErrOperationFailed) {
			orderInfoOut, err = service.Order().Info(ctx, &dto.OrderInfoIn{
				OrderID: in.OrderID,
			})
			if err == nil {
				switch orderInfoOut.Status {
				case constant.OrderStatusCancelled:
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
		CancelType:   constant.IdentityTypeSystem,
		CancelReason: in.CancelReason,
	}); svcErr != nil {
		g.Log().Error(ctx, svcErr)
	}

	return &dto.OrderCancelBySystemOut{}, nil
}
