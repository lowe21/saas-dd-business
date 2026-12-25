package driver

import (
	"context"
	"fmt"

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

// LocationReport 司机位置上报
//
// 参数:
//   - ctx: 上下文
//   - in.DriverID: 司机编号
//   - in.Longitude: 经度
//   - in.Latitude: 纬度
//   - in.Timestamp: 时间戳；单位：毫秒
//
// 返回:
//   - out: 无
//   - err: 错误
func (d *Driver) LocationReport(ctx context.Context, in *dto.DriverLocationReportIn) (out *dto.DriverLocationReportOut, err error) {
	luaLocationReportOut, err := service.Lua().LocationReport(ctx, &dto.LuaLocationReportIn{
		Key:       fmt.Sprintf(constant.DriverLocationKeyFormat, g.Server().GetName(), in.DriverID),
		DriverID:  in.DriverID,
		Longitude: in.Longitude,
		Latitude:  in.Latitude,
		Timestamp: in.Timestamp,
		MaxFuture: constant.DriverLocationMaxFuture,
		TTL:       constant.DriverLocationTTL,
	})
	if err != nil {
		return
	}

	driverWorkInfoOut, err := service.Driver().WorkInfo(ctx, &dto.DriverWorkInfoIn{
		DriverID: in.DriverID,
	})
	if err != nil {
		return
	}
	if driverWorkInfoOut.IsListening && (driverWorkInfoOut.Status == constant.DriverWorkStatusIdle || driverWorkInfoOut.Status == constant.DriverWorkStatusPendingAccept) && luaLocationReportOut.Status {
		driverEmploymentSignupInfoOut, svcErr := service.Driver().EmploymentSignupInfo(ctx, &dto.DriverEmploymentSignupInfoIn{
			DriverID: in.DriverID,
			RegionID: driverWorkInfoOut.RegionID,
		})
		if svcErr != nil {
			err = svcErr
			return
		}

		isInvalid := true
		if driverEmploymentSignupInfoOut.Status == constant.DriverEmploymentSignupStatusSigned {
			driverAccountInfoOut, svcErr := service.Driver().AccountInfo(ctx, &dto.DriverAccountInfoIn{
				DriverID: in.DriverID,
			})
			if svcErr != nil {
				err = svcErr
				return
			}
			if driverAccountInfoOut.Balance >= constant.DriverAccountMinBalance {
				isInvalid = false
			}
		}

		if isInvalid {
			if err = model.Transaction[po.DriverWork](ctx, dao.DriverWork, func(ctx context.Context, _ gdb.TX) (err error) {
				if err = model.UpdateOneOrFail[po.DriverWork](ctx, dao.DriverWork, &do.DriverWork{
					IsListening: false,
					Status:      constant.DriverWorkStatusIdle,
					Version:     model.Increment(dao.DriverWork.Version, 1),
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

				_, err = model.Insert[po.DriverWorkLog](ctx, dao.DriverWorkLog, &do.DriverWorkLog{
					DriverId:  in.DriverID,
					Longitude: in.Longitude,
					Latitude:  in.Latitude,
					Status:    false,
				})
				return
			}, model.WithTXRetries(1)); err != nil {
				if !errcode.Is(err, errcode.ErrOperationFailed) {
					return
				}
			} else {
				if _, svcErr = service.Geo().RemoveIdleDriver(ctx, &dto.GeoRemoveIdleDriverIn{
					DriverID: in.DriverID,
					RegionID: driverWorkInfoOut.RegionID,
				}); svcErr != nil {
					g.Log().Error(ctx, svcErr)
				}
			}
		} else {
			if _, svcErr = service.Geo().SetIdleDriver(ctx, &dto.GeoSetIdleDriverIn{
				DriverID:  in.DriverID,
				RegionID:  driverWorkInfoOut.RegionID,
				Longitude: in.Longitude,
				Latitude:  in.Latitude,
			}); svcErr != nil {
				g.Log().Error(ctx, svcErr)
			}
		}
	}
	if driverWorkInfoOut.Status == constant.DriverWorkStatusDriving {
		if _, err = service.Order().Track(ctx, &dto.OrderTrackIn{
			OrderID:   driverWorkInfoOut.OrderID,
			DriverID:  in.DriverID,
			Longitude: in.Longitude,
			Latitude:  in.Latitude,
			Timestamp: in.Timestamp,
		}); err != nil {
			return
		}
	}

	return &dto.DriverLocationReportOut{}, nil
}
