package order

import (
	"context"

	"github.com/gogf/gf/v2/container/gset"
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

// DispatchByMixed 混合派单
//
// 参数:
//   - ctx: 上下文
//   - in.OrderID: 订单编号
//   - in.Version: 乐观锁版本号
//
// 返回:
//   - out: 无
//   - err: 错误
func (o *Order) DispatchByMixed(ctx context.Context, in *dto.OrderDispatchByMixedIn) (out *dto.OrderDispatchByMixedOut, err error) {
	defer func() {
		if err == nil && out == nil {
			out = &dto.OrderDispatchByMixedOut{}
		}
	}()

	orderInfoOut, err := service.Order().InfoOrNil(ctx, &dto.OrderInfoIn{
		OrderID: in.OrderID,
	})
	if err != nil {
		return
	}
	if orderInfoOut == nil || (orderInfoOut.Status != constant.OrderStatusCreated && orderInfoOut.Status != constant.OrderStatusDispatching) {
		_, err = service.Order().DispatchFinish(ctx, &dto.OrderDispatchFinishIn{
			OrderID: in.OrderID,
		})
		return
	}

	orderDispatchScheduleInfoOut, err := service.Order().DispatchScheduleInfoOrNil(ctx, &dto.OrderDispatchScheduleInfoIn{
		OrderID: in.OrderID,
	})
	if err != nil || orderDispatchScheduleInfoOut == nil || orderDispatchScheduleInfoOut.Version != in.Version {
		return
	}

	now := gtime.Now()

	if !orderDispatchScheduleInfoOut.DeadlineAt.After(now) {
		_, err = service.MQ().OrderCancel(ctx, &dto.MQOrderCancelIn{
			OrderID:      in.OrderID,
			CancelReason: "派单超时",
			Version:      in.Version,
		})
		return
	}
	if orderDispatchScheduleInfoOut.NextAt.After(now) {
		_, err = service.MQ().OrderDispatch(ctx, &dto.MQOrderDispatchIn{
			OrderID:        in.OrderID,
			DispatchPolicy: orderDispatchScheduleInfoOut.DispatchPolicy,
			Version:        in.Version,
			Delay:          orderDispatchScheduleInfoOut.NextAt.Sub(now).Milliseconds(),
		})
		return
	}

	entities, err := model.FindAll[po.OrderDispatchDriver](ctx, dao.OrderDispatchDriver, model.WithFields(
		dao.OrderDispatchDriver.DriverId, dao.OrderDispatchDriver.Status, dao.OrderDispatchDriver.ExpiredAt, dao.OrderDispatchDriver.Version,
	), model.WithCondition(gdb.Map{
		dao.OrderDispatchDriver.OrderId: in.OrderID,
	}))
	if err != nil {
		return
	}

	driverIDs := gset.NewStrSet()
	nextAt := gtime.New()
	for _, entity := range entities {
		driverIDs.Add(entity.DriverId)
		if entity.Status == constant.OrderDispatchDriverStatusNotified && entity.ExpiredAt.After(now) {
			if nextAt.IsZero() || entity.ExpiredAt.Before(nextAt) {
				nextAt = entity.ExpiredAt
			}
		}
	}
	hadActive := !nextAt.IsZero()

	availableList := make([]*dto.DriverAvailableItem, 0)
	if !hadActive {
		driverAcceptListOut, svcErr := service.Driver().AvailableList(ctx, &dto.DriverAvailableListIn{
			RegionID:  orderInfoOut.RegionID,
			Longitude: orderInfoOut.OriginLongitude,
			Latitude:  orderInfoOut.OriginLatitude,
		})
		if svcErr != nil {
			err = svcErr
			return
		}

		availableList = make([]*dto.DriverAvailableItem, 0, len(driverAcceptListOut.List))
		for _, item := range driverAcceptListOut.List {
			if !driverIDs.Contains(item.DriverID) {
				availableList = append(availableList, item)
			}
		}
	}
	offeredList := make([]*dto.DriverAvailableItem, 0, len(availableList))

	if err = model.Transaction[po.OrderDispatchSchedule](ctx, dao.OrderDispatchSchedule, func(ctx context.Context, _ gdb.TX) (err error) {
		now = gtime.Now()

		if orderInfoOut.Status == constant.OrderStatusCreated {
			if err = model.UpdateOneOrFail[po.Order](ctx, dao.Order, &do.Order{
				Status:        constant.OrderStatusDispatching,
				DispatchingAt: now,
				Version: gdb.Counter{
					Field: dao.Order.Version,
					Value: 1,
				},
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
				Content:      "开始派单",
				CreatedAt:    now,
			}); err != nil {
				return
			}
		} else {
			if err = model.UpdateOneOrFail[po.Order](ctx, dao.Order, &do.Order{
				Version: gdb.Counter{
					Field: dao.Order.Version,
					Value: 1,
				},
			}, model.WithUK(gdb.Map{
				dao.Order.OrderId: in.OrderID,
			}), model.WithCondition(gdb.Map{
				dao.Order.Status:  orderInfoOut.Status,
				dao.Order.Version: orderInfoOut.Version,
			})); err != nil {
				return
			}
		}

		nextAt = gtime.New()

		for _, entity := range entities {
			if entity.Status != constant.OrderDispatchDriverStatusNotified {
				continue
			}
			if !entity.ExpiredAt.After(now) {
				if err = model.UpdateOneOrFail[po.OrderDispatchDriver](ctx, dao.OrderDispatchDriver, &do.OrderDispatchDriver{
					Status: constant.OrderDispatchDriverStatusExpired,
					Version: gdb.Counter{
						Field: dao.OrderDispatchDriver.Version,
						Value: 1,
					},
				}, model.WithUK(gdb.Map{
					dao.OrderDispatchDriver.OrderId:  in.OrderID,
					dao.OrderDispatchDriver.DriverId: entity.DriverId,
				}), model.WithCondition(gdb.Map{
					dao.OrderDispatchDriver.Status:  entity.Status,
					dao.OrderDispatchDriver.Version: entity.Version,
				})); err != nil {
					if errcode.Is(err, errcode.ErrOperationFailed) {
						continue
					}
					return
				}

				if _, err = model.UpdateOne[po.DriverWork](ctx, dao.DriverWork, &do.DriverWork{
					Status: constant.DriverWorkStatusIdle,
					Version: gdb.Counter{
						Field: dao.DriverWork.Version,
						Value: 1,
					},
				}, model.WithUK(gdb.Map{
					dao.DriverWork.DriverId: entity.DriverId,
				}), model.WithCondition(gdb.Map{
					dao.DriverWork.OrderId: "",
					dao.DriverWork.Status:  constant.DriverWorkStatusWaitingAccept,
				})); err != nil {
					return
				}
				continue
			}
			if nextAt.IsZero() || entity.ExpiredAt.Before(nextAt) {
				nextAt = entity.ExpiredAt
			}
		}

		offeredList = offeredList[:0]

		for _, availableItem := range availableList {
			if len(entities) == 0 && len(offeredList) > 0 {
				break
			}
			if err = model.UpdateOneOrFail[po.DriverWork](ctx, dao.DriverWork, &do.DriverWork{
				Status: constant.DriverWorkStatusWaitingAccept,
				Version: gdb.Counter{
					Field: dao.DriverWork.Version,
					Value: 1,
				},
			}, model.WithUK(gdb.Map{
				dao.DriverWork.DriverId: availableItem.DriverID,
			}), model.WithCondition(gdb.Map{
				dao.DriverWork.RegionId:    orderInfoOut.RegionID,
				dao.DriverWork.OrderId:     "",
				dao.DriverWork.IsListening: true,
				dao.DriverWork.Status:      constant.DriverWorkStatusIdle,
				dao.DriverWork.Version:     availableItem.Version,
			})); err != nil {
				if errcode.Is(err, errcode.ErrOperationFailed) {
					continue
				}
				return
			}
			offeredList = append(offeredList, availableItem)
		}

		now = gtime.Now()

		for _, offeredItem := range offeredList {
			if _, err = model.Insert[po.OrderLog](ctx, dao.OrderLog, &do.OrderLog{
				OrderId:      in.OrderID,
				OperatorType: constant.IdentityTypeSystem,
				OperatorName: "系统",
				Content:      "派单给司机：" + offeredItem.Name,
			}); err != nil {
				return
			}

			expiredAt := now.Add(constant.OrderDispatchLease)
			if nextAt.IsZero() || expiredAt.Before(nextAt) {
				nextAt = expiredAt
			}

			if _, err = model.Insert[po.OrderDispatchDriver](ctx, dao.OrderDispatchDriver, &do.OrderDispatchDriver{
				OrderId:   in.OrderID,
				DriverId:  offeredItem.DriverID,
				Status:    constant.OrderDispatchDriverStatusNotified,
				ExpiredAt: expiredAt,
			}); err != nil {
				return
			}
		}

		now = gtime.Now()
		if nextAt.IsZero() || !nextAt.After(now) {
			delay := constant.OrderDispatchRetryDelay
			if nextAt.IsZero() && !hadActive {
				delay = constant.OrderDispatchLease
			}
			nextAt = now.Add(delay)
		}
		if nextAt.After(orderDispatchScheduleInfoOut.DeadlineAt) {
			nextAt = orderDispatchScheduleInfoOut.DeadlineAt
		}

		return model.UpdateOneOrFail[po.OrderDispatchSchedule](ctx, dao.OrderDispatchSchedule, &do.OrderDispatchSchedule{
			Round: gdb.Counter{
				Field: dao.OrderDispatchSchedule.Round,
				Value: 1,
			},
			NextAt: nextAt,
			Version: gdb.Counter{
				Field: dao.OrderDispatchSchedule.Version,
				Value: 1,
			},
		}, model.WithUK(gdb.Map{
			dao.OrderDispatchSchedule.OrderId: in.OrderID,
		}), model.WithCondition(gdb.Map{
			model.WhereLTE(dao.OrderDispatchSchedule.NextAt):    now,
			model.WhereGT(dao.OrderDispatchSchedule.DeadlineAt): now,
			dao.OrderDispatchSchedule.Version:                   in.Version,
		}))
	}, model.WithTXRetries(1)); err != nil {
		if errcode.Is(err, errcode.ErrOperationFailed) {
			_, err = service.Order().DispatchFail(ctx, &dto.OrderDispatchFailIn{
				OrderID: in.OrderID,
				Version: in.Version,
			})
		}
		return
	}

	for _, offeredItem := range offeredList {
		if len(entities) > 0 {
			_, svcErr := service.Notice().DriverOrderGrab(ctx, &dto.NoticeDriverOrderGrabIn{
				DriverID:           offeredItem.DriverID,
				OrderID:            in.OrderID,
				OriginAddress:      orderInfoOut.OriginAddress,
				DestinationAddress: orderInfoOut.DestinationAddress,
			})
			if svcErr != nil {
				g.Log().Error(ctx, svcErr)
			}
		} else {
			_, svcErr := service.Notice().DriverOrderAccept(ctx, &dto.NoticeDriverOrderAcceptIn{
				DriverID:           offeredItem.DriverID,
				OrderID:            in.OrderID,
				OriginAddress:      orderInfoOut.OriginAddress,
				DestinationAddress: orderInfoOut.DestinationAddress,
			})
			if svcErr != nil {
				g.Log().Error(ctx, svcErr)
			}
		}
	}

	if _, err = service.MQ().OrderDispatch(ctx, &dto.MQOrderDispatchIn{
		OrderID:        in.OrderID,
		DispatchPolicy: orderDispatchScheduleInfoOut.DispatchPolicy,
		Version:        in.Version + 1,
		Delay:          nextAt.Sub(gtime.Now()).Milliseconds(),
	}); err != nil {
		return
	}

	return &dto.OrderDispatchByMixedOut{}, nil
}
