package driver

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
	driverInfoOut, err := service.Driver().Info(ctx, &dto.DriverInfoIn{
		DriverID: in.DriverID,
	})
	if err != nil {
		return
	}
	if driverInfoOut.Status != constant.DriverStatusNormal {
		switch driverInfoOut.Status {
		case constant.DriverStatusUnjoined:
			err = errcode.New(errcode.ErrValidationFailed, "请先完成入驻申请")
			return
		case constant.DriverStatusDisabled:
			err = errcode.New(errcode.ErrValidationFailed, "账号已禁用")
			return
		default:
			err = errcode.New(errcode.ErrValidationFailed, "司机状态无效")
			return
		}
	}

	driverWorkInfoOut, err := service.Driver().WorkInfo(ctx, &dto.DriverWorkInfoIn{
		DriverID: in.DriverID,
	})
	if err != nil {
		return
	}
	if driverWorkInfoOut.IsListening == in.Status {
		if in.Status {
			err = errcode.New(errcode.ErrValidationFailed, "听单状态已开启")
		} else {
			err = errcode.New(errcode.ErrValidationFailed, "听单状态已关闭")
		}
		return
	}
	if driverWorkInfoOut.Status != constant.DriverWorkStatusIdle {
		switch driverWorkInfoOut.Status {
		case constant.DriverWorkStatusPendingAccept:
			err = errcode.New(errcode.ErrValidationFailed, "待接单")
			return
		case constant.DriverWorkStatusAccepted, constant.DriverWorkStatusGoingOrigin, constant.DriverWorkStatusArrivedOrigin, constant.DriverWorkStatusWaiting, constant.DriverWorkStatusDriving, constant.DriverWorkStatusArrivedDestination:
			err = errcode.New(errcode.ErrValidationFailed, "存在进行中订单")
			return
		default:
			err = errcode.New(errcode.ErrValidationFailed, "司机工作状态无效")
			return
		}
	}

	driverRegionInfoOut := &dto.DriverRegionInfoOut{
		RegionID: driverWorkInfoOut.RegionID,
	}

	if in.Status {
		regionLocationOut, svcErr := service.Region().Location(ctx, &dto.RegionLocationIn{
			Longitude: in.Longitude,
			Latitude:  in.Latitude,
		})
		if svcErr != nil {
			err = svcErr
			return
		}

		driverRegionInfoOut, svcErr = service.Driver().RegionInfoOrNil(ctx, &dto.DriverRegionInfoIn{
			DriverID: in.DriverID,
			RegionID: regionLocationOut.RegionID,
		})
		if svcErr != nil {
			err = svcErr
			return
		}
		if driverRegionInfoOut == nil {
			err = errcode.New(errcode.ErrValidationFailed, "无法在当前区域听单")
			return
		}

		driverEmploymentSignupInfoOut, svcErr := service.Driver().EmploymentSignupInfo(ctx, &dto.DriverEmploymentSignupInfoIn{
			DriverID: in.DriverID,
			RegionID: driverRegionInfoOut.RegionID,
		})
		if svcErr != nil {
			err = svcErr
			return
		}
		if driverEmploymentSignupInfoOut.Status != constant.DriverEmploymentSignupStatusSigned {
			switch driverEmploymentSignupInfoOut.Status {
			case constant.DriverEmploymentSignupStatusUnsigned:
				err = errcode.New(errcode.ErrValidationFailed, "未签约")
				return
			case constant.DriverEmploymentSignupStatusExpired:
				err = errcode.New(errcode.ErrValidationFailed, "签约已过期")
				return
			default:
				err = errcode.New(errcode.ErrValidationFailed, "签约状态无效")
				return
			}
		}
	}

	if err = model.Transaction[po.Driver](ctx, dao.Driver, func(ctx context.Context, _ gdb.TX) (err error) {
		if in.Status {
			exist, modErr := model.Exist[po.DriverEmploymentSignup](ctx, dao.DriverEmploymentSignup, model.WithCondition(gdb.Map{
				dao.DriverEmploymentSignup.DriverId:                 in.DriverID,
				dao.DriverEmploymentSignup.RegionId:                 driverRegionInfoOut.RegionID,
				model.WhereGT(dao.DriverEmploymentSignup.ExpiredAt): gtime.Now(),
			}))
			if modErr != nil {
				return modErr
			}
			if !exist {
				return errcode.New(errcode.ErrValidationFailed, "签约已过期")
			}

			exist, modErr = model.Exist[po.DriverRegion](ctx, dao.DriverRegion, model.WithCondition(gdb.Map{
				dao.DriverRegion.DriverId: in.DriverID,
				dao.DriverRegion.RegionId: driverRegionInfoOut.RegionID,
			}))
			if modErr != nil {
				return modErr
			}
			if !exist {
				return errcode.New(errcode.ErrValidationFailed, "无法在当前区域听单")
			}
		}

		if err = model.UpdateOneOrFail[po.Driver](ctx, dao.Driver, &do.Driver{
			Version: model.Increment(dao.Driver.Version, 1),
		}, model.WithUK(gdb.Map{
			dao.Driver.DriverId: in.DriverID,
		}), model.WithInvalidateUK(gdb.Map{
			dao.Driver.PhoneNumber: driverInfoOut.PhoneNumber,
		}), model.WithCondition(gdb.Map{
			dao.Driver.Status:  driverInfoOut.Status,
			dao.Driver.Version: driverInfoOut.Version,
		})); err != nil {
			return
		}

		if err = model.UpdateOneOrFail[po.DriverWork](ctx, dao.DriverWork, &do.DriverWork{
			RegionId:    driverRegionInfoOut.RegionID,
			IsListening: in.Status,
			Status:      constant.DriverWorkStatusIdle,
			Version:     model.Increment(dao.DriverWork.Version, 1),
		}, model.WithUK(gdb.Map{
			dao.DriverWork.DriverId: in.DriverID,
		}), model.WithCondition(gdb.Map{
			dao.DriverWork.RegionId: driverWorkInfoOut.RegionID,
			dao.DriverWork.Status:   driverWorkInfoOut.Status,
			dao.DriverWork.Version:  driverWorkInfoOut.Version,
		})); err != nil {
			return
		}

		_, err = model.Insert[po.DriverWorkLog](ctx, dao.DriverWorkLog, &do.DriverWorkLog{
			DriverId:  in.DriverID,
			Longitude: in.Longitude,
			Latitude:  in.Latitude,
			Status:    in.Status,
		})
		return
	}, model.WithTXRetries(1)); err != nil {
		if errcode.Is(err, errcode.ErrOperationFailed) {
			err = errcode.New(err, "听单状态变更失败")
		}
		return
	}

	if driverWorkInfoOut.RegionID != "" && (driverWorkInfoOut.RegionID != driverRegionInfoOut.RegionID || !in.Status) {
		if _, svcErr := service.Geo().RemoveIdleDriver(ctx, &dto.GeoRemoveIdleDriverIn{
			DriverID: in.DriverID,
			RegionID: driverWorkInfoOut.RegionID,
		}); svcErr != nil {
			g.Log().Error(ctx, svcErr)
		}
	}

	if in.Status {
		if _, svcErr := service.Geo().SetIdleDriver(ctx, &dto.GeoSetIdleDriverIn{
			DriverID:  in.DriverID,
			RegionID:  driverRegionInfoOut.RegionID,
			Longitude: in.Longitude,
			Latitude:  in.Latitude,
		}); svcErr != nil {
			g.Log().Error(ctx, svcErr)
		}
	}

	return &dto.DriverListeningChangeOut{}, nil
}
