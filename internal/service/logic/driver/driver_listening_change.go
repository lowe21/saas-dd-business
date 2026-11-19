package driver

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/errcode"
	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/do"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// ListeningChange 司机听单状态变更
//
// 参数:
//   - ctx: 上下文
//   - in.DriverID: 司机编号
//   - in.Longitude: 经度
//   - in.Latitude: 纬度
//   - in.Status: 状态；true=开启，false=关闭
//
// 返回:
//   - out: 无
//   - err: 错误
func (d *Driver) ListeningChange(ctx context.Context, in *dto.DriverListeningChangeIn) (out *dto.DriverListeningChangeOut, err error) {
	if err = model.Transaction[po.Driver](ctx, dao.Driver, func(ctx context.Context, _ gdb.TX) (err error) {
		driverEntity, err := model.FindOne[po.Driver](ctx, dao.Driver, model.WithUK(gdb.Map{
			dao.Driver.DriverId: in.DriverID,
		}), model.WithForUpdate())
		if err != nil {
			return
		}
		if in.Status {
			switch driverEntity.Status {
			case constant.DriverStatusUnjoined:
				err = errcode.New(errcode.ErrValidationFailed, "请先完成入驻申请")
				return
			case constant.DriverStatusNormal:
			case constant.DriverStatusDisabled:
				err = errcode.New(errcode.ErrValidationFailed, "账号已禁用")
				return
			default:
				err = errcode.New(errcode.ErrValidationFailed, "未知状态")
				return
			}
		}

		driverWorkEntity, err := model.FindOne[po.DriverWork](ctx, dao.DriverWork, model.WithUK(gdb.Map{
			dao.DriverWork.DriverId: in.DriverID,
		}), model.WithForUpdate())
		if err != nil {
			return
		}
		if driverWorkEntity == nil {
			if _, err = model.Insert[po.DriverWork](ctx, dao.DriverWork, &do.DriverWork{
				DriverId: in.DriverID,
			}, model.WithInvalidateUK(gdb.Map{
				dao.DriverWork.DriverId: in.DriverID,
			})); err != nil {
				return
			}
			driverWorkEntity = &po.DriverWork{}
		}

		switch driverWorkEntity.Status {
		case constant.DriverWorkStatusEmpty, constant.DriverWorkStatusNotListening, constant.DriverWorkStatusListening:
		case constant.DriverWorkStatusAccepted, constant.DriverWorkStatusReadied, constant.DriverWorkStatusWaiting, constant.DriverWorkStatusDriving, constant.DriverWorkStatusWaitingMidway, constant.DriverWorkStatusArrived:
			err = errcode.New(errcode.ErrValidationFailed, "订单进行中无法操作")
			return
		default:
			err = errcode.New(errcode.ErrValidationFailed, "未知状态")
			return
		}

		status := constant.DriverWorkStatusNotListening
		if in.Status {
			status = constant.DriverWorkStatusListening
		}

		if _, err = model.UpdateOne[po.DriverWork](ctx, dao.DriverWork, &do.DriverWork{
			Status: status,
		}, model.WithUK(gdb.Map{
			dao.DriverWork.DriverId: in.DriverID,
		}), model.WithCondition(gdb.Map{
			dao.DriverWork.Status: []string{constant.DriverWorkStatusEmpty, constant.DriverWorkStatusNotListening, constant.DriverWorkStatusListening},
		})); err != nil {
			return
		}
		return
	}); err != nil {
		return
	}

	if in.Status {
		if _, err := service.Geo().SetIdleDriver(ctx, &dto.GeoSetIdleDriverIn{
			DriverID:  in.DriverID,
			Longitude: in.Longitude,
			Latitude:  in.Latitude,
		}); err != nil {
			g.Log().Error(ctx, err)
		}
	} else {
		if _, err := service.Geo().RemoveIdleDriver(ctx, &dto.GeoRemoveIdleDriverIn{
			DriverID: in.DriverID,
		}); err != nil {
			g.Log().Error(ctx, err)
		}
	}

	return &dto.DriverListeningChangeOut{}, nil
}
