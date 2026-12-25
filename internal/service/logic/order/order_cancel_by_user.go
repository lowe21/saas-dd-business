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
	orderInfoOut, err := service.Order().Info(ctx, &dto.OrderInfoIn{
		OrderID: in.OrderID,
	})
	if err != nil {
		return
	}
	if orderInfoOut.UserID != in.UserID {
		err = errcode.New(errcode.ErrNotFound, "订单不存在")
		return
	}

	if _, err = service.Order().CheckCancelByUser(ctx, &dto.OrderCheckCancelByUserIn{
		Status: orderInfoOut.Status,
	}); err != nil {
		return
	}

	now := gtime.Now()

	orderBillingCalculateOut := &dto.OrderBillingCalculateOut{}
	if orderInfoOut.Status != constant.OrderStatusCreated && orderInfoOut.Status != constant.OrderStatusDispatching {
		orderBillingCalculateOut, err = service.Order().BillingCalculate(ctx, &dto.OrderBillingCalculateIn{
			OrderID: in.OrderID,
			Now:     now,
		})
		if err != nil {
			return
		}
	}

	feeDetails := make([]*dto.OrderCancelFeeItem, len(orderBillingCalculateOut.FeeDetails))
	for i, feeItem := range orderBillingCalculateOut.FeeDetails {
		feeDetails[i] = &dto.OrderCancelFeeItem{
			FeeCode:     feeItem.FeeCode,
			FeeName:     feeItem.FeeName,
			FeeDescribe: feeItem.FeeDescribe,
			FeeAmount:   feeItem.FeeAmount,
		}
	}

	orderId := ""
	paymentMethod := ""
	status := constant.OrderStatusCancelled
	if orderBillingCalculateOut.TotalAmount > 0 {
		orderId = in.OrderID
		paymentMethod = constant.PaymentMethodOnline
		status = constant.OrderStatusUnpaid
	}
	operatorName := orderInfoOut.OrdererName
	if orderInfoOut.PaymentType == constant.PaymentTypePassenger {
		operatorName = orderInfoOut.PassengerName
	}
	cancelCountLeft := constant.UserDailyOrderCancelLimit

	if err = model.Transaction[po.Order](ctx, dao.Order, func(ctx context.Context, _ gdb.TX) (err error) {
		if err = model.UpdateOneOrFail[po.Order](ctx, dao.Order, &do.Order{
			PaymentMethod: paymentMethod,
			OrderAmount:   orderBillingCalculateOut.TotalAmount,
			TotalAmount:   orderBillingCalculateOut.TotalAmount,
			Status:        status,
			CancelType:    constant.IdentityTypeUser,
			CancelReason:  in.CancelReason,
			CancelledAt:   now,
			Version:       model.Increment(dao.Order.Version, 1),
		}, model.WithUK(gdb.Map{
			dao.Order.OrderId: in.OrderID,
		}), model.WithCondition(gdb.Map{
			dao.Order.UserId:  in.UserID,
			dao.Order.Status:  orderInfoOut.Status,
			dao.Order.Version: orderInfoOut.Version,
		})); err != nil {
			return
		}

		if err = model.UpdateOneOrFail[po.UserOrderCurrent](ctx, dao.UserOrderCurrent, &do.UserOrderCurrent{
			OrderId: orderId,
			Version: model.Increment(dao.UserOrderCurrent.Version, 1),
		}, model.WithUK(gdb.Map{
			dao.UserOrderCurrent.UserId: in.UserID,
		}), model.WithCondition(gdb.Map{
			dao.UserOrderCurrent.OrderId: in.OrderID,
		})); err != nil {
			return
		}

		if orderInfoOut.DriverID != "" {
			if err = model.UpdateOneOrFail[po.DriverWork](ctx, dao.DriverWork, &do.DriverWork{
				OrderId: "",
				Status:  constant.DriverWorkStatusIdle,
				Version: model.Increment(dao.DriverWork.Version, 1),
			}, model.WithUK(gdb.Map{
				dao.DriverWork.DriverId: orderInfoOut.DriverID,
			}), model.WithCondition(gdb.Map{
				dao.DriverWork.OrderId: in.OrderID,
				dao.DriverWork.Status:  []string{constant.DriverWorkStatusAccepted, constant.DriverWorkStatusGoingOrigin, constant.DriverWorkStatusArrivedOrigin, constant.DriverWorkStatusWaiting},
			})); err != nil {
				return
			}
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
		} else {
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

			if _, err = model.DeleteOne[po.OrderBillingSchedule](ctx, dao.OrderBillingSchedule, model.WithUK(gdb.Map{
				dao.OrderBillingSchedule.OrderId: in.OrderID,
			})); err != nil {
				return
			}
		}

		if _, err = model.Insert[po.OrderLog](ctx, dao.OrderLog, &do.OrderLog{
			OrderId:      in.OrderID,
			OperatorId:   in.UserID,
			OperatorType: constant.IdentityTypeUser,
			OperatorName: operatorName,
			Content:      "取消订单，原因：" + in.CancelReason,
			CreatedAt:    now,
		}); err != nil {
			return
		}

		if _, err = model.Insert[po.UserOrderCancel](ctx, dao.UserOrderCancel, &do.UserOrderCancel{
			UserId:      in.UserID,
			Date:        now,
			CancelCount: 1,
		}, model.WithInvalidateUK(gdb.Map{
			dao.UserOrderCancel.UserId: in.UserID,
			dao.UserOrderCancel.Date:   now.Format("Y-m-d"),
		}), model.WithDuplicate(gdb.Map{
			dao.UserOrderCancel.CancelCount: model.Increment(dao.UserOrderCancel.CancelCount, 1),
			dao.UserOrderCancel.UpdatedAt:   dao.UserOrderCancel.UpdatedAt,
		})); err != nil {
			return
		}

		entity, err := model.FindOne[po.UserOrderCancel](ctx, dao.UserOrderCancel, model.WithUK(gdb.Map{
			dao.UserOrderCancel.UserId: in.UserID,
			dao.UserOrderCancel.Date:   now.Format("Y-m-d"),
		}))
		if err != nil {
			return
		}

		cancelCountLeft = max(constant.UserDailyOrderCancelLimit-entity.CancelCount, 0)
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

	if orderInfoOut.DriverID != "" {
		driverWorkInfoOut, svcErr := service.Driver().WorkInfo(ctx, &dto.DriverWorkInfoIn{
			DriverID: orderInfoOut.DriverID,
		})
		if svcErr != nil {
			g.Log().Error(ctx, svcErr)
		} else {
			if driverWorkInfoOut.OrderID == "" && driverWorkInfoOut.IsListening && driverWorkInfoOut.Status == constant.DriverWorkStatusIdle {
				driverLocationInfo, _ := service.Driver().LocationInfoOrNil(ctx, &dto.DriverLocationInfoIn{
					DriverID: orderInfoOut.DriverID,
				})
				if driverLocationInfo != nil {
					if _, svcErr = service.Geo().SetIdleDriver(ctx, &dto.GeoSetIdleDriverIn{
						DriverID:  orderInfoOut.DriverID,
						RegionID:  driverWorkInfoOut.RegionID,
						Longitude: driverLocationInfo.Longitude,
						Latitude:  driverLocationInfo.Latitude,
					}); svcErr != nil {
						g.Log().Error(ctx, svcErr)
					}
				}
			}
		}

		if _, svcErr = service.Notice().DriverOrderStatusChanged(ctx, &dto.NoticeDriverOrderStatusChangedIn{
			DriverID:     orderInfoOut.DriverID,
			OrderID:      in.OrderID,
			Status:       constant.OrderStatusCancelled,
			CancelType:   constant.IdentityTypeUser,
			CancelReason: in.CancelReason,
		}); svcErr != nil {
			g.Log().Error(ctx, svcErr)
		}
	}

	return &dto.OrderCancelByUserOut{
		FeeDetails:      feeDetails,
		TotalAmount:     orderBillingCalculateOut.TotalAmount,
		CancelCountLeft: cancelCountLeft,
	}, nil
}
