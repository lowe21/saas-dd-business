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

// DispatchBySystem 系统派单
//
// 参数:
//   - ctx: 上下文
//   - in.OrderID: 订单编号
//   - in.Version: 版本
//
// 返回:
//   - out: 无
//   - err: 错误
func (o *Order) DispatchBySystem(ctx context.Context, in *dto.OrderDispatchBySystemIn) (out *dto.OrderDispatchBySystemOut, err error) {
	defer func() {
		if err == nil && out == nil {
			out = &dto.OrderDispatchBySystemOut{}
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
	if err != nil || orderDispatchScheduleInfoOut == nil {
		return
	}
	if orderDispatchScheduleInfoOut.Version != in.Version {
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
		dao.OrderDispatchDriver.DriverId, dao.OrderDispatchDriver.NoticeCount, dao.OrderDispatchDriver.Status, dao.OrderDispatchDriver.ExpiredAt, dao.OrderDispatchDriver.Version,
	), model.WithCondition(gdb.Map{
		dao.OrderDispatchDriver.OrderId: in.OrderID,
	}))
	if err != nil {
		return
	}

	dispatchList := make(map[string]*po.OrderDispatchDriver, len(entities))
	hadActive := false
	for _, entity := range entities {
		dispatchList[entity.DriverId] = entity
		if entity.Status == constant.OrderDispatchDriverStatusNotified && (entity.NoticeCount < constant.OrderDispatchNoticeMaxCount || entity.ExpiredAt.After(now)) {
			hadActive = true
		}
	}

	availableList := make([]*dto.DriverAvailableItem, 0)
	if !hadActive {
		driverAcceptListOut, svcErr := service.Driver().AvailableList(ctx, &dto.DriverAvailableListIn{
			RegionID:  orderInfoOut.RegionID,
			Longitude: orderInfoOut.OriginLongitude,
			Latitude:  orderInfoOut.OriginLatitude,
		})
		if svcErr != nil {
			g.Log().Error(ctx, svcErr)
		}
		if driverAcceptListOut != nil {
			availableList = make([]*dto.DriverAvailableItem, 0, len(driverAcceptListOut.List))
			for _, item := range driverAcceptListOut.List {
				if _, ok := dispatchList[item.DriverID]; !ok {
					availableList = append(availableList, item)
				}
			}
		}
	}

	acceptDriverIDs := make([]string, 0, 1)
	expiredDriverIDs := make([]string, 0, len(dispatchList)+len(availableList))
	nextAt := (*gtime.Time)(nil)

	if err = model.Transaction[po.OrderDispatchSchedule](ctx, dao.OrderDispatchSchedule, func(ctx context.Context, _ gdb.TX) (err error) {
		now = gtime.Now()

		if orderInfoOut.Status == constant.OrderStatusCreated {
			if err = model.UpdateOneOrFail[po.Order](ctx, dao.Order, &do.Order{
				Status:        constant.OrderStatusDispatching,
				DispatchingAt: now,
				Version:       model.Increment(dao.Order.Version, 1),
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
		}

		acceptDriverIDs = acceptDriverIDs[:0]
		expiredDriverIDs = expiredDriverIDs[:0]
		nextAt = gtime.New()

		for _, dispatchItem := range dispatchList {
			if dispatchItem.Status != constant.OrderDispatchDriverStatusNotified {
				continue
			}

			now = gtime.Now()

			if !dispatchItem.ExpiredAt.After(now) {
				exist, modErr := model.Exist[po.DriverEmploymentSignup](ctx, dao.DriverEmploymentSignup, model.WithCondition(gdb.Map{
					dao.DriverEmploymentSignup.DriverId:                 dispatchItem.DriverId,
					dao.DriverEmploymentSignup.RegionId:                 orderInfoOut.RegionID,
					model.WhereGT(dao.DriverEmploymentSignup.ExpiredAt): now,
				}))
				if modErr != nil {
					return modErr
				}
				if exist {
					exist, modErr = model.Exist[po.DriverAccount](ctx, dao.DriverAccount, model.WithCondition(gdb.Map{
						dao.DriverAccount.DriverId:                dispatchItem.DriverId,
						model.WhereGTE(dao.DriverAccount.Balance): constant.DriverAccountMinBalance,
					}))
					if modErr != nil {
						return modErr
					}
				}
				if !exist {
					if err = model.UpdateOneOrFail[po.OrderDispatchDriver](ctx, dao.OrderDispatchDriver, &do.OrderDispatchDriver{
						Status:    constant.OrderDispatchDriverStatusExpired,
						ExpiredAt: now,
						Version:   model.Increment(dao.OrderDispatchDriver.Version, 1),
					}, model.WithUK(gdb.Map{
						dao.OrderDispatchDriver.OrderId:  in.OrderID,
						dao.OrderDispatchDriver.DriverId: dispatchItem.DriverId,
					}), model.WithCondition(gdb.Map{
						dao.OrderDispatchDriver.Status:  constant.OrderDispatchDriverStatusNotified,
						dao.OrderDispatchDriver.Version: dispatchItem.Version,
					})); err != nil {
						return
					}

					if err = model.UpdateOneOrFail[po.DriverWork](ctx, dao.DriverWork, &do.DriverWork{
						IsListening: false,
						Status:      constant.DriverWorkStatusIdle,
						Version:     model.Increment(dao.DriverWork.Version, 1),
					}, model.WithUK(gdb.Map{
						dao.DriverWork.DriverId: dispatchItem.DriverId,
					}), model.WithCondition(gdb.Map{
						dao.DriverWork.RegionId:    orderInfoOut.RegionID,
						dao.DriverWork.IsListening: true,
						dao.DriverWork.Status:      []string{constant.DriverWorkStatusIdle, constant.DriverWorkStatusPendingAccept},
					})); err != nil {
						if !errcode.Is(err, errcode.ErrOperationFailed) {
							return
						}
					} else {
						if _, err = model.Insert[po.DriverWorkLog](ctx, dao.DriverWorkLog, &do.DriverWorkLog{
							DriverId: dispatchItem.DriverId,
							Status:   false,
						}); err != nil {
							return
						}

						expiredDriverIDs = append(expiredDriverIDs, dispatchItem.DriverId)
					}
					continue
				}

				if dispatchItem.NoticeCount < constant.OrderDispatchNoticeMaxCount {
					expiredAt := now.Add(constant.OrderDispatchLease)

					if err = model.UpdateOneOrFail[po.OrderDispatchDriver](ctx, dao.OrderDispatchDriver, &do.OrderDispatchDriver{
						NoticeCount: model.Increment(dao.OrderDispatchDriver.NoticeCount, 1),
						ExpiredAt:   expiredAt,
						Version:     model.Increment(dao.OrderDispatchDriver.Version, 1),
					}, model.WithUK(gdb.Map{
						dao.OrderDispatchDriver.OrderId:  in.OrderID,
						dao.OrderDispatchDriver.DriverId: dispatchItem.DriverId,
					}), model.WithCondition(gdb.Map{
						dao.OrderDispatchDriver.Status:  dispatchItem.Status,
						dao.OrderDispatchDriver.Version: dispatchItem.Version,
					})); err != nil {
						return
					}

					acceptDriverIDs = append(acceptDriverIDs, dispatchItem.DriverId)
					if nextAt.IsZero() || expiredAt.Before(nextAt) {
						nextAt = expiredAt
					}
				} else {
					if err = model.UpdateOneOrFail[po.OrderDispatchDriver](ctx, dao.OrderDispatchDriver, &do.OrderDispatchDriver{
						Status:  constant.OrderDispatchDriverStatusExpired,
						Version: model.Increment(dao.OrderDispatchDriver.Version, 1),
					}, model.WithUK(gdb.Map{
						dao.OrderDispatchDriver.OrderId:  in.OrderID,
						dao.OrderDispatchDriver.DriverId: dispatchItem.DriverId,
					}), model.WithCondition(gdb.Map{
						dao.OrderDispatchDriver.Status:  dispatchItem.Status,
						dao.OrderDispatchDriver.Version: dispatchItem.Version,
					})); err != nil {
						return
					}

					if _, err = model.UpdateOne[po.DriverWork](ctx, dao.DriverWork, &do.DriverWork{
						Status:  constant.DriverWorkStatusIdle,
						Version: model.Increment(dao.DriverWork.Version, 1),
					}, model.WithUK(gdb.Map{
						dao.DriverWork.DriverId: dispatchItem.DriverId,
					}), model.WithCondition(gdb.Map{
						dao.DriverWork.Status: constant.DriverWorkStatusPendingAccept,
					})); err != nil {
						return
					}
				}
				continue
			}
			if nextAt.IsZero() || dispatchItem.ExpiredAt.Before(nextAt) {
				nextAt = dispatchItem.ExpiredAt
			}
		}

		if nextAt.IsZero() {
			for _, availableItem := range availableList {
				now = gtime.Now()

				exist, modErr := model.Exist[po.DriverEmploymentSignup](ctx, dao.DriverEmploymentSignup, model.WithCondition(gdb.Map{
					dao.DriverEmploymentSignup.DriverId:                 availableItem.DriverID,
					dao.DriverEmploymentSignup.RegionId:                 orderInfoOut.RegionID,
					model.WhereGT(dao.DriverEmploymentSignup.ExpiredAt): now,
				}))
				if modErr != nil {
					return modErr
				}
				if exist {
					exist, modErr = model.Exist[po.DriverAccount](ctx, dao.DriverAccount, model.WithCondition(gdb.Map{
						dao.DriverAccount.DriverId:                availableItem.DriverID,
						model.WhereGTE(dao.DriverAccount.Balance): constant.DriverAccountMinBalance,
					}))
					if modErr != nil {
						return modErr
					}
				}
				if !exist {
					if err = model.UpdateOneOrFail[po.DriverWork](ctx, dao.DriverWork, &do.DriverWork{
						IsListening: false,
						Status:      constant.DriverWorkStatusIdle,
						Version:     model.Increment(dao.DriverWork.Version, 1),
					}, model.WithUK(gdb.Map{
						dao.DriverWork.DriverId: availableItem.DriverID,
					}), model.WithCondition(gdb.Map{
						dao.DriverWork.RegionId:    orderInfoOut.RegionID,
						dao.DriverWork.IsListening: true,
						dao.DriverWork.Status:      constant.DriverWorkStatusIdle,
						dao.DriverWork.Version:     availableItem.Version,
					})); err != nil {
						if !errcode.Is(err, errcode.ErrOperationFailed) {
							return
						}
					} else {
						if _, err = model.Insert[po.DriverWorkLog](ctx, dao.DriverWorkLog, &do.DriverWorkLog{
							DriverId: availableItem.DriverID,
							Status:   false,
						}); err != nil {
							return
						}

						expiredDriverIDs = append(expiredDriverIDs, availableItem.DriverID)
					}
					continue
				}

				if err = model.UpdateOneOrFail[po.DriverWork](ctx, dao.DriverWork, &do.DriverWork{
					Status:  constant.DriverWorkStatusPendingAccept,
					Version: model.Increment(dao.DriverWork.Version, 1),
				}, model.WithUK(gdb.Map{
					dao.DriverWork.DriverId: availableItem.DriverID,
				}), model.WithCondition(gdb.Map{
					dao.DriverWork.RegionId:    orderInfoOut.RegionID,
					dao.DriverWork.IsListening: true,
					dao.DriverWork.Status:      constant.DriverWorkStatusIdle,
					dao.DriverWork.Version:     availableItem.Version,
				})); err != nil {
					if errcode.Is(err, errcode.ErrOperationFailed) {
						continue
					}
					return
				}

				now = gtime.Now()
				nextAt = now.Add(constant.OrderDispatchLease)

				if _, err = model.Insert[po.OrderDispatchDriver](ctx, dao.OrderDispatchDriver, &do.OrderDispatchDriver{
					OrderId:     in.OrderID,
					DriverId:    availableItem.DriverID,
					NoticeCount: 1,
					Status:      constant.OrderDispatchDriverStatusNotified,
					ExpiredAt:   nextAt,
					CreatedAt:   now,
				}); err != nil {
					return
				}

				if _, err = model.Insert[po.OrderLog](ctx, dao.OrderLog, &do.OrderLog{
					OrderId:      in.OrderID,
					OperatorType: constant.IdentityTypeSystem,
					OperatorName: "系统",
					Content:      "派单给司机：" + availableItem.Name,
					CreatedAt:    now,
				}); err != nil {
					return
				}

				acceptDriverIDs = append(acceptDriverIDs, availableItem.DriverID)
				break
			}
		}

		now = gtime.Now()
		if nextAt.IsZero() {
			if len(expiredDriverIDs) > 0 {
				nextAt = now.Add(constant.OrderDispatchRetryDelay)
			} else {
				nextAt = now.Add(constant.OrderDispatchLease)
			}
		} else if !nextAt.After(now) {
			nextAt = now.Add(constant.OrderDispatchRetryDelay)
		}
		if nextAt.After(orderDispatchScheduleInfoOut.DeadlineAt) {
			nextAt = orderDispatchScheduleInfoOut.DeadlineAt
		}

		return model.UpdateOneOrFail[po.OrderDispatchSchedule](ctx, dao.OrderDispatchSchedule, &do.OrderDispatchSchedule{
			Round:   model.Increment(dao.OrderDispatchSchedule.Round, 1),
			NextAt:  nextAt,
			Version: model.Increment(dao.OrderDispatchSchedule.Version, 1),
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

	if _, svcErr := service.MQ().OrderDispatch(ctx, &dto.MQOrderDispatchIn{
		OrderID:        in.OrderID,
		DispatchPolicy: orderDispatchScheduleInfoOut.DispatchPolicy,
		Version:        in.Version + 1,
		Delay:          nextAt.Sub(gtime.Now()).Milliseconds(),
	}); svcErr != nil {
		g.Log().Error(ctx, svcErr)
	}

	for _, driverID := range acceptDriverIDs {
		if _, svcErr := service.Notice().DriverOrderAccept(ctx, &dto.NoticeDriverOrderAcceptIn{
			DriverID:           driverID,
			OrderID:            in.OrderID,
			OriginAddress:      orderInfoOut.OriginAddress,
			DestinationAddress: orderInfoOut.DestinationAddress,
		}); svcErr != nil {
			g.Log().Error(ctx, svcErr)
		}
	}

	for _, driverID := range expiredDriverIDs {
		if _, svcErr := service.Geo().RemoveIdleDriver(ctx, &dto.GeoRemoveIdleDriverIn{
			DriverID: driverID,
			RegionID: orderInfoOut.RegionID,
		}); svcErr != nil {
			g.Log().Error(ctx, svcErr)
		}
	}

	return &dto.OrderDispatchBySystemOut{}, nil
}
