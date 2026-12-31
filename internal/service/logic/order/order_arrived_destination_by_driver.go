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
	"saas-dd-business/util"
)

// ArrivedDestinationByDriver 到达目的地
//
// 参数:
//   - ctx: 上下文
//   - in.DriverID: 司机编号
//   - in.OrderID: 订单编号
//   - in.Longitude: 经度
//   - in.Latitude: 纬度
//
// 返回:
//   - out: 无
//   - err: 错误
func (o *Order) ArrivedDestinationByDriver(ctx context.Context, in *dto.OrderArrivedDestinationByDriverIn) (out *dto.OrderArrivedDestinationByDriverOut, err error) {
	defer func() {
		if err == nil && out == nil {
			out = &dto.OrderArrivedDestinationByDriverOut{}
		}
	}()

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
	if orderInfoOut.Status != constant.OrderStatusDriving {
		switch orderInfoOut.Status {
		case constant.OrderStatusArrivedDestination:
		case constant.OrderStatusCancelled:
			err = errcode.New(errcode.ErrValidationFailed, "订单已取消")
		default:
			err = errcode.New(errcode.ErrValidationFailed, "订单状态无效")
		}
		return
	}

	orderTrackFinishOut, err := service.Order().TrackFinish(ctx, &dto.OrderTrackFinishIn{
		OrderID:   in.OrderID,
		DriverID:  in.DriverID,
		Longitude: in.Longitude,
		Latitude:  in.Latitude,
		Timestamp: gtime.TimestampMilli(),
	})
	if err != nil {
		if errcode.Is(err, errcode.ErrOperationFailed) {
			orderInfoOut, err = service.Order().Info(ctx, &dto.OrderInfoIn{
				OrderID: in.OrderID,
			})
			if err != nil || orderInfoOut.Status == constant.OrderStatusArrivedDestination {
				return
			}
			err = errcode.New(errcode.ErrOperationFailed, "订单轨迹保存失败")
		}
		return
	}

	now := gtime.NewFromTimeStamp(orderTrackFinishOut.Timestamp)

	orderBillingCalculateOut, err := service.Order().BillingCalculate(ctx, &dto.OrderBillingCalculateIn{
		OrderID:        in.OrderID,
		DrivingMileage: orderTrackFinishOut.DrivingMileage,
		Now:            now,
	})
	if err != nil {
		return
	}

	if err = model.Transaction[po.Order](ctx, dao.Order, func(ctx context.Context, _ gdb.TX) (err error) {
		if err = model.UpdateOneOrFail[po.Order](ctx, dao.Order, &do.Order{
			EndLongitude:         orderTrackFinishOut.Longitude,
			EndLatitude:          orderTrackFinishOut.Latitude,
			OrderAmount:          orderBillingCalculateOut.TotalAmount,
			TotalAmount:          orderBillingCalculateOut.TotalAmount,
			Status:               constant.OrderStatusArrivedDestination,
			ArrivedDestinationAt: now,
			Version:              model.Increment(dao.Order.Version, 1),
		}, model.WithUK(gdb.Map{
			dao.Order.OrderId: in.OrderID,
		}), model.WithCondition(gdb.Map{
			dao.Order.DriverId: orderInfoOut.DriverID,
			dao.Order.Status:   orderInfoOut.Status,
			dao.Order.Version:  orderInfoOut.Version,
		})); err != nil {
			return
		}

		if err = model.UpdateOneOrFail[po.OrderActive](ctx, dao.OrderActive, &do.OrderActive{
			Status: constant.OrderStatusArrivedDestination,
		}, model.WithUK(gdb.Map{
			dao.OrderActive.OrderId: in.OrderID,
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

		if err = model.UpdateOneOrFail[po.DriverWork](ctx, dao.DriverWork, &do.DriverWork{
			Status:  constant.DriverWorkStatusArrivedDestination,
			Version: model.Increment(dao.DriverWork.Version, 1),
		}, model.WithUK(gdb.Map{
			dao.DriverWork.DriverId: in.DriverID,
		}), model.WithCondition(gdb.Map{
			dao.DriverWork.OrderId: in.OrderID,
			dao.DriverWork.Status:  constant.DriverWorkStatusDriving,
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
			Content:      "到达目的地",
			Longitude:    orderTrackFinishOut.Longitude,
			Latitude:     orderTrackFinishOut.Latitude,
			CreatedAt:    now,
		}); err != nil {
			return
		}

		_, err = model.Insert[po.OrderTrackArchive](ctx, dao.OrderTrackArchive, &do.OrderTrackArchive{
			OrderId: in.OrderID,
			NextAt:  now,
		}, model.WithInvalidateUK(gdb.Map{
			dao.OrderTrackArchive.OrderId: in.OrderID,
		}), model.WithDuplicate(gdb.Map{
			dao.OrderTrackArchive.OrderId: gdb.Raw(dao.OrderTrackArchive.OrderId),
		}))
		return
	}, model.WithTXRetries(1)); err != nil {
		if errcode.Is(err, errcode.ErrOperationFailed) {
			orderInfoOut, err = service.Order().Info(ctx, &dto.OrderInfoIn{
				OrderID: in.OrderID,
			})
			if err == nil {
				switch orderInfoOut.Status {
				case constant.OrderStatusArrivedDestination:
				case constant.OrderStatusCancelled:
					err = errcode.New(errcode.ErrValidationFailed, "订单已取消")
				default:
					err = errcode.ErrOperationFailed
				}
			}
		}
		return
	}

	drivingMileage := util.MetersToKilometers(orderBillingCalculateOut.DrivingMileage)
	drivingDuration := util.SecondsToMinutes(orderBillingCalculateOut.DrivingDuration)
	waitingDuration := util.SecondsToMinutes(orderBillingCalculateOut.WaitingDuration)
	totalAmount := orderBillingCalculateOut.TotalAmount
	version := orderBillingCalculateOut.Version + 1

	if _, svcErr := service.Notice().DriverOrderBillingInfo(ctx, &dto.NoticeDriverOrderBillingInfoIn{
		DriverID:        in.DriverID,
		OrderID:         in.OrderID,
		DrivingMileage:  drivingMileage,
		DrivingDuration: drivingDuration,
		WaitingDuration: waitingDuration,
		TotalAmount:     totalAmount,
		Version:         version,
	}); svcErr != nil {
		g.Log().Error(ctx, svcErr)
	}

	if _, svcErr := service.Notice().UserOrderBillingInfo(ctx, &dto.NoticeUserOrderBillingInfoIn{
		UserID:          orderInfoOut.UserID,
		OrderID:         in.OrderID,
		DrivingMileage:  drivingMileage,
		DrivingDuration: drivingDuration,
		WaitingDuration: waitingDuration,
		TotalAmount:     totalAmount,
		Version:         version,
	}); svcErr != nil {
		g.Log().Error(ctx, svcErr)
	}

	if _, svcErr := service.Notice().UserOrderStatusChanged(ctx, &dto.NoticeUserOrderStatusChangedIn{
		UserID:  orderInfoOut.UserID,
		OrderID: in.OrderID,
		Status:  constant.OrderStatusArrivedDestination,
	}); svcErr != nil {
		g.Log().Error(ctx, svcErr)
	}

	return &dto.OrderArrivedDestinationByDriverOut{}, nil
}
