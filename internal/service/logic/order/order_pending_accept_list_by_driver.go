package order

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/gtime"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// PendingAcceptListByDriver 司机待接订单列表
//
// 参数:
//   - ctx: 上下文
//   - in.DriverID: 司机编号
//
// 返回:
//   - out.List: 列表
//   - err: 错误
func (o *Order) PendingAcceptListByDriver(ctx context.Context, in *dto.OrderPendingAcceptListByDriverIn) (out *dto.OrderPendingAcceptListByDriverOut, err error) {
	defer func() {
		if err == nil && out == nil {
			out = &dto.OrderPendingAcceptListByDriverOut{}
		}
	}()

	driverWorkInfoOut, err := service.Driver().WorkInfo(ctx, &dto.DriverWorkInfoIn{
		DriverID: in.DriverID,
	})
	if err != nil {
		return
	}
	if !driverWorkInfoOut.IsListening || (driverWorkInfoOut.Status != constant.DriverWorkStatusIdle && driverWorkInfoOut.Status != constant.DriverWorkStatusPendingAccept) {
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
		return
	}

	driverAccountInfoOut, err := service.Driver().AccountInfo(ctx, &dto.DriverAccountInfoIn{
		DriverID: in.DriverID,
	})
	if err != nil {
		return
	}
	if driverAccountInfoOut.Balance < constant.DriverAccountMinBalance {
		return
	}

	entities, err := model.FindAll[po.OrderDispatchDriver](ctx, dao.OrderDispatchDriver, model.WithFields(
		dao.OrderDispatchDriver.Id, dao.OrderDispatchDriver.OrderId,
	), model.WithCondition(gdb.Map{
		dao.OrderDispatchDriver.DriverId:                 in.DriverID,
		dao.OrderDispatchDriver.Status:                   constant.OrderDispatchDriverStatusNotified,
		model.WhereGT(dao.OrderDispatchDriver.ExpiredAt): gtime.Now(),
	}), model.WithOrder(
		dao.OrderDispatchDriver.ExpiredAt, model.Desc,
	), model.WithOrder(
		dao.OrderDispatchDriver.OrderId, model.Desc,
	))
	if err != nil {
		return
	}

	list := make([]*dto.OrderPendingAcceptItem, 0, len(entities))
	for _, entity := range entities {
		orderInfoOut, svcErr := service.Order().InfoOrNil(ctx, &dto.OrderInfoIn{
			OrderID: entity.OrderId,
		})
		if svcErr != nil {
			err = svcErr
			return
		}
		if orderInfoOut == nil || orderInfoOut.RegionID != driverWorkInfoOut.RegionID || orderInfoOut.Status != constant.OrderStatusDispatching {
			continue
		}

		isGrab := orderInfoOut.DispatchPolicy == constant.OrderDispatchPolicyGRAB
		if orderInfoOut.DispatchPolicy == constant.OrderDispatchPolicyMIXED {
			isGrab, err = model.Exist[po.OrderDispatchDriver](ctx, dao.OrderDispatchDriver, model.WithCondition(gdb.Map{
				dao.OrderDispatchDriver.OrderId:           entity.OrderId,
				model.WhereLT(dao.OrderDispatchDriver.Id): entity.Id,
			}))
			if err != nil {
				return
			}
		}

		status := constant.DriverWorkStatusPendingAccept
		if isGrab {
			status = constant.DriverWorkStatusIdle
		}

		if driverWorkInfoOut.Status == status {
			list = append(list, &dto.OrderPendingAcceptItem{
				OrderID:            entity.OrderId,
				OriginAddress:      orderInfoOut.OriginAddress,
				DestinationAddress: orderInfoOut.DestinationAddress,
				IsGrab:             isGrab,
			})
		}
	}

	return &dto.OrderPendingAcceptListByDriverOut{
		List: list,
	}, nil
}
