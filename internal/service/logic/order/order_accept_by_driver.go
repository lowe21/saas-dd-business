package order

import (
	"context"
	"fmt"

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

// AcceptByDriver 司机接单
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
func (o *Order) AcceptByDriver(ctx context.Context, in *dto.OrderAcceptByDriverIn) (out *dto.OrderAcceptByDriverOut, err error) {
	orderInfoOut, err := service.Order().Info(ctx, &dto.OrderInfoIn{
		OrderID: in.OrderID,
	})
	if err != nil {
		return
	}
	if orderInfoOut.Status != constant.OrderStatusDispatching {
		switch orderInfoOut.Status {
		case constant.OrderStatusAccepted:
			if orderInfoOut.DriverID == in.DriverID {
				err = errcode.New(errcode.ErrValidationFailed, "已接单")
			} else {
				err = errcode.New(errcode.ErrValidationFailed, "已被其他司机接单")
			}
		case constant.OrderStatusCancelled:
			err = errcode.New(errcode.ErrValidationFailed, "订单已取消")
		default:
			err = errcode.New(errcode.ErrValidationFailed, "订单状态无效")
		}
		return
	}

	driverInfoOut, err := service.Driver().Info(ctx, &dto.DriverInfoIn{
		DriverID: in.DriverID,
	})
	if err != nil {
		return
	}
	if driverInfoOut.Status != constant.DriverStatusNormal {
		switch driverInfoOut.Status {
		case constant.DriverStatusUnjoined:
			err = errcode.New(errcode.ErrValidationFailed, "未入驻不能接单")
		case constant.DriverStatusDisabled:
			err = errcode.New(errcode.ErrValidationFailed, "账号已禁用不能接单")
		default:
			err = errcode.New(errcode.ErrValidationFailed, "司机状态无效")
		}
		return
	}

	driverWorkInfoOut, err := service.Driver().WorkInfo(ctx, &dto.DriverWorkInfoIn{
		DriverID: in.DriverID,
	})
	if err != nil {
		return
	}
	if driverWorkInfoOut.RegionID != orderInfoOut.RegionID {
		err = errcode.New(errcode.ErrNotFound, "订单不存在")
		return
	}
	if !driverWorkInfoOut.IsListening {
		err = errcode.New(errcode.ErrValidationFailed, "未开启听单")
		return
	}
	if driverWorkInfoOut.Status != constant.DriverWorkStatusIdle && driverWorkInfoOut.Status != constant.DriverWorkStatusPendingAccept {
		if driverWorkInfoOut.Status == constant.DriverWorkStatusAccepted {
			err = errcode.New(errcode.ErrValidationFailed, "已接单")
		} else {
			err = errcode.New(errcode.ErrValidationFailed, "当前状态不能接单")
		}
		return
	}

	driverEmploymentSignupInfoOut, err := service.Driver().EmploymentSignupInfo(ctx, &dto.DriverEmploymentSignupInfoIn{
		DriverID: in.DriverID,
		RegionID: driverWorkInfoOut.RegionID,
	})
	if err != nil {
		return
	}
	if driverEmploymentSignupInfoOut.Status != constant.DriverEmploymentSignupStatusSigned {
		switch driverEmploymentSignupInfoOut.Status {
		case constant.DriverEmploymentSignupStatusUnsigned:
			err = errcode.New(errcode.ErrValidationFailed, "未签约不能接单")
		case constant.DriverEmploymentSignupStatusExpired:
			err = errcode.New(errcode.ErrValidationFailed, "签约已过期不能接单")
		default:
			err = errcode.New(errcode.ErrValidationFailed, "签约状态无效")
		}
		return
	}

	driverAccountInfoOut, err := service.Driver().AccountInfo(ctx, &dto.DriverAccountInfoIn{
		DriverID: in.DriverID,
	})
	if err != nil {
		return
	}
	if driverAccountInfoOut.Balance < constant.DriverAccountMinBalance {
		err = errcode.New(errcode.ErrValidationFailed, fmt.Sprintf("账户余额不足%.2f元不能接单", constant.DriverAccountMinBalance))
		return
	}

	now := gtime.Now()

	if err = model.Transaction[po.Order](ctx, dao.Order, func(ctx context.Context, _ gdb.TX) (err error) {
		if err = model.UpdateOneOrFail[po.Order](ctx, dao.Order, &do.Order{
			DriverId:          in.DriverID,
			DriverPhoneNumber: driverInfoOut.PhoneNumber,
			DriverName:        driverInfoOut.Name,
			Status:            constant.OrderStatusAccepted,
			AcceptedAt:        now,
			Version:           model.Increment(dao.Order.Version, 1),
		}, model.WithUK(gdb.Map{
			dao.Order.OrderId: in.OrderID,
		}), model.WithCondition(gdb.Map{
			dao.Order.Status:  orderInfoOut.Status,
			dao.Order.Version: orderInfoOut.Version,
		})); err != nil {
			return
		}

		if err = model.UpdateOneOrFail[po.OrderBilling](ctx, dao.OrderBilling, &do.OrderBilling{
			Status:  constant.OrderBillingStatusInProgress,
			Version: model.Increment(dao.OrderBilling.Version, 1),
		}, model.WithUK(gdb.Map{
			dao.OrderBilling.OrderId: in.OrderID,
		}), model.WithCondition(gdb.Map{
			dao.OrderBilling.Status: constant.OrderBillingStatusNotStarted,
		})); err != nil {
			return
		}

		if err = model.UpdateOneOrFail[po.DriverWork](ctx, dao.DriverWork, &do.DriverWork{
			OrderId: in.OrderID,
			Status:  constant.DriverWorkStatusAccepted,
			Version: model.Increment(dao.DriverWork.Version, 1),
		}, model.WithUK(gdb.Map{
			dao.DriverWork.DriverId: in.DriverID,
		}), model.WithCondition(gdb.Map{
			dao.DriverWork.RegionId:    driverWorkInfoOut.RegionID,
			dao.DriverWork.IsListening: driverWorkInfoOut.IsListening,
			dao.DriverWork.Status:      driverWorkInfoOut.Status,
			dao.DriverWork.Version:     driverWorkInfoOut.Version,
		})); err != nil {
			return
		}

		if _, err = model.Insert[po.OrderActive](ctx, dao.OrderActive, &do.OrderActive{
			OrderId:   in.OrderID,
			DriverId:  in.DriverID,
			Status:    constant.OrderStatusAccepted,
			CreatedAt: now,
		}); err != nil {
			return
		}

		if _, err = model.Insert[po.OrderBillingSchedule](ctx, dao.OrderBillingSchedule, &do.OrderBillingSchedule{
			OrderId: in.OrderID,
			NextAt:  now.Add(constant.OrderBillingInterval),
		}, model.WithInvalidateUK(gdb.Map{
			dao.OrderBillingSchedule.OrderId: in.OrderID,
		})); err != nil {
			return
		}

		if _, err = model.Insert[po.OrderLog](ctx, dao.OrderLog, &do.OrderLog{
			OrderId:      in.OrderID,
			OperatorId:   in.DriverID,
			OperatorType: constant.IdentityTypeDriver,
			OperatorName: driverInfoOut.Name,
			Content:      "接单成功",
			Longitude:    in.Longitude,
			Latitude:     in.Latitude,
			CreatedAt:    now,
		}); err != nil {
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
				case constant.OrderStatusAccepted:
					if orderInfoOut.DriverID == in.DriverID {
						err = errcode.New(errcode.ErrValidationFailed, "已接单")
					} else {
						err = errcode.New(errcode.ErrValidationFailed, "已被其他司机接单")
					}
				case constant.OrderStatusCancelled:
					err = errcode.New(errcode.ErrValidationFailed, "订单已取消")
				default:
					err = errcode.New(errcode.ErrOperationFailed, "接单失败")
				}
			}
		}
		return
	}

	if _, svcErr := service.Geo().RemoveIdleDriver(ctx, &dto.GeoRemoveIdleDriverIn{
		DriverID: in.DriverID,
		RegionID: driverWorkInfoOut.RegionID,
	}); svcErr != nil {
		g.Log().Error(ctx, svcErr)
	}

	if _, svcErr := service.MQ().OrderBilling(ctx, &dto.MQOrderBillingIn{
		OrderID: in.OrderID,
		Delay:   now.Add(constant.OrderBillingInterval).Sub(gtime.Now()).Milliseconds(),
	}); svcErr != nil {
		g.Log().Error(ctx, svcErr)
	}

	if _, svcErr := service.Notice().UserOrderStatusChanged(ctx, &dto.NoticeUserOrderStatusChangedIn{
		UserID:  orderInfoOut.UserID,
		OrderID: in.OrderID,
		Status:  constant.OrderStatusAccepted,
	}); svcErr != nil {
		g.Log().Error(ctx, svcErr)
	}

	return &dto.OrderAcceptByDriverOut{}, nil
}
