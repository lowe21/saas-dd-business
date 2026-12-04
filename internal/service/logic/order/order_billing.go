package order

import (
	"context"
	"math"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/do"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// Billing 订单计费
//
// 参数:
//   - ctx: 上下文
//   - in.OrderID: 订单编号
//
// 返回:
// - out: 无
// - err: 错误
func (o *Order) Billing(ctx context.Context, in *dto.OrderBillingIn) (out *dto.OrderBillingOut, err error) {
	defer func() {
		if err == nil && out == nil {
			out = &dto.OrderBillingOut{}
		}
	}()

	now := gtime.Now()

	orderBillingScheduleInfoOut, err := service.Order().BillingScheduleInfoOrNil(ctx, &dto.OrderBillingScheduleInfoIn{
		OrderID: in.OrderID,
	})
	if err != nil || orderBillingScheduleInfoOut == nil {
		return
	}
	if orderBillingScheduleInfoOut.NextAt.After(now) {
		return
	}

	orderInfoOut, err := service.Order().InfoOrNil(ctx, &dto.OrderInfoIn{
		OrderID: in.OrderID,
	})
	if err != nil || orderInfoOut == nil {
		return
	}

	switch orderInfoOut.Status {
	case constant.OrderStatusAccepted, constant.OrderStatusGoingOrigin, constant.OrderStatusArrivedOrigin, constant.OrderStatusWaiting, constant.OrderStatusDriving, constant.OrderStatusArrivedDestination:
		if orderInfoOut.Status == constant.OrderStatusDriving || orderInfoOut.Status == constant.OrderStatusArrivedDestination {
			for {
				orderTrackSyncOut, svcErr := service.Order().TrackSync(ctx, &dto.OrderTrackSyncIn{
					OrderID: in.OrderID,
				})
				if svcErr != nil {
					err = svcErr
					return
				}
				if !orderTrackSyncOut.HasMore {
					break
				}
			}
		}

		orderBillingCalculateOut, svcErr := service.Order().BillingCalculate(ctx, &dto.OrderBillingCalculateIn{
			OrderID: in.OrderID,
			Now:     now,
		})
		if svcErr != nil {
			err = svcErr
			return
		}

		nextAt := gtime.New()

		if err = model.Transaction[po.Order](ctx, dao.Order, func(ctx context.Context, _ gdb.TX) (err error) {
			if orderInfoOut.Status == constant.OrderStatusArrivedDestination {
				if err = model.UpdateOneOrFail[po.Order](ctx, dao.Order, &do.Order{
					TotalAmount: orderBillingCalculateOut.TotalAmount,
					Version:     model.Increment(dao.Order.Version, 1),
				}, model.WithUK(gdb.Map{
					dao.Order.OrderId: in.OrderID,
				}), model.WithCondition(gdb.Map{
					dao.Order.Status:  orderInfoOut.Status,
					dao.Order.Version: orderInfoOut.Version,
				})); err != nil {
					return
				}

				if err = model.UpdateOneOrFail[po.OrderBilling](ctx, dao.OrderBilling, &do.OrderBilling{
					DrivingMileage:  orderBillingCalculateOut.DrivingMileage,
					DrivingDuration: orderBillingCalculateOut.DrivingDuration,
					WaitingDuration: orderBillingCalculateOut.WaitingDuration,
					FeeDetails:      orderBillingCalculateOut.FeeDetails,
					TotalAmount:     orderBillingCalculateOut.TotalAmount,
					Status:          constant.OrderBillingStatusFinished,
					Version:         model.Increment(dao.OrderBilling.Version, 1),
				}, model.WithUK(gdb.Map{
					dao.OrderBilling.OrderId: in.OrderID,
				}), model.WithCondition(gdb.Map{
					dao.OrderBilling.Version: orderBillingCalculateOut.Version,
				})); err != nil {
					return
				}

				return model.DeleteOneOrFail[po.OrderBillingSchedule](ctx, dao.OrderBillingSchedule, model.WithUK(gdb.Map{
					dao.OrderBillingSchedule.OrderId: in.OrderID,
				}), model.WithCondition(gdb.Map{
					dao.OrderBillingSchedule.NextAt: orderBillingScheduleInfoOut.NextAt,
				}))
			}

			if err = model.UpdateOneOrFail[po.OrderBilling](ctx, dao.OrderBilling, &do.OrderBilling{
				DrivingMileage:  orderBillingCalculateOut.DrivingMileage,
				DrivingDuration: orderBillingCalculateOut.DrivingDuration,
				WaitingDuration: orderBillingCalculateOut.WaitingDuration,
				FeeDetails:      orderBillingCalculateOut.FeeDetails,
				TotalAmount:     orderBillingCalculateOut.TotalAmount,
				Version:         model.Increment(dao.OrderBilling.Version, 1),
			}, model.WithUK(gdb.Map{
				dao.OrderBilling.OrderId: in.OrderID,
			}), model.WithCondition(gdb.Map{
				dao.OrderBilling.Status:  constant.OrderBillingStatusInProgress,
				dao.OrderBilling.Version: orderBillingCalculateOut.Version,
			})); err != nil {
				return
			}

			nextAt = gtime.Now().Add(constant.OrderBillingInterval)

			err = model.UpdateOneOrFail[po.OrderBillingSchedule](ctx, dao.OrderBillingSchedule, gdb.Map{
				dao.OrderBillingSchedule.NextAt: nextAt,
			}, model.WithUK(gdb.Map{
				dao.OrderBillingSchedule.OrderId: in.OrderID,
			}), model.WithCondition(gdb.Map{
				dao.OrderBillingSchedule.NextAt: orderBillingScheduleInfoOut.NextAt,
			}))
			return
		}, model.WithTXRetries(1)); err != nil {
			return
		}

		if orderInfoOut.Status != constant.OrderStatusArrivedDestination {
			if _, svcErr = service.MQ().OrderBilling(ctx, &dto.MQOrderBillingIn{
				OrderID: in.OrderID,
				Delay:   nextAt.Sub(gtime.Now()).Milliseconds(),
			}); svcErr != nil {
				g.Log().Error(ctx, svcErr)
			}
		}

		drivingMileage := math.Ceil(orderBillingCalculateOut.DrivingMileage/100) / 10
		drivingDuration := int(math.Ceil(float64(orderBillingCalculateOut.DrivingDuration) / 60))
		waitingDuration := int(math.Ceil(float64(orderBillingCalculateOut.WaitingDuration) / 60))

		if _, noticeErr := service.Notice().DriverOrderBillingInfo(ctx, &dto.NoticeDriverOrderBillingInfoIn{
			DriverID:        orderInfoOut.DriverID,
			OrderID:         in.OrderID,
			DrivingMileage:  drivingMileage,
			DrivingDuration: drivingDuration,
			WaitingDuration: waitingDuration,
			TotalAmount:     orderBillingCalculateOut.TotalAmount,
			Version:         orderBillingCalculateOut.Version + 1,
		}); noticeErr != nil {
			g.Log().Error(ctx, noticeErr)
		}

		if _, svcErr = service.Notice().UserOrderBillingInfo(ctx, &dto.NoticeUserOrderBillingInfoIn{
			UserID:          orderInfoOut.UserID,
			OrderID:         in.OrderID,
			DrivingMileage:  drivingMileage,
			DrivingDuration: drivingDuration,
			WaitingDuration: waitingDuration,
			TotalAmount:     orderBillingCalculateOut.TotalAmount,
			Version:         orderBillingCalculateOut.Version + 1,
		}); svcErr != nil {
			g.Log().Error(ctx, svcErr)
		}
	default:
		if _, err = model.DeleteOne[po.OrderBillingSchedule](ctx, dao.OrderBillingSchedule, model.WithUK(gdb.Map{
			dao.OrderBillingSchedule.OrderId: in.OrderID,
		}), model.WithCondition(gdb.Map{
			dao.OrderBillingSchedule.NextAt: orderBillingScheduleInfoOut.NextAt,
		})); err != nil {
			return
		}
	}

	return &dto.OrderBillingOut{}, nil
}
