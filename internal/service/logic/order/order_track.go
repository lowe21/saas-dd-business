package order

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/frame/g"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// Track 订单轨迹
//
// 参数:
//   - ctx: 上下文
//   - in.OrderID: 订单编号
//   - in.DriverID: 司机编号
//   - in.Longitude: 经度
//   - in.Latitude: 纬度
//   - in.Timestamp: 时间戳；单位：毫秒
//
// 返回:
//   - out: 无
//   - err: 错误
func (o *Order) Track(ctx context.Context, in *dto.OrderTrackIn) (out *dto.OrderTrackOut, err error) {
	luaTrackSaveOut, err := service.Lua().TrackSave(ctx, &dto.LuaTrackSaveIn{
		Key:       fmt.Sprintf(constant.OrderTrackKeyFormat, g.Server().GetName(), in.OrderID),
		GroupID:   in.DriverID,
		Longitude: in.Longitude,
		Latitude:  in.Latitude,
		Timestamp: in.Timestamp,
		MaxGap:    constant.OrderTrackMaxGap,
		MaxFuture: constant.OrderTrackMaxFuture,
		MaxSpeed:  constant.OrderTrackMaxSpeed,
		TTL:       constant.OrderTrackTTL,
	})
	if err != nil {
		return
	}
	if luaTrackSaveOut.Status == constant.TrackStatusNeedRecovery {
		orderTrackRecoveryOut, svcErr := service.Order().TrackRecovery(ctx, &dto.OrderTrackRecoveryIn{
			OrderID:    in.OrderID,
			DriverID:   in.DriverID,
			Longitude:  in.Longitude,
			Latitude:   in.Latitude,
			Timestamp:  in.Timestamp,
			RecoveryAt: luaTrackSaveOut.RecoveryAt,
		})
		if svcErr != nil {
			err = svcErr
			return
		}
		if orderTrackRecoveryOut.IsReady {
			if _, err = service.Lua().TrackSave(ctx, &dto.LuaTrackSaveIn{
				Key:       fmt.Sprintf(constant.OrderTrackKeyFormat, g.Server().GetName(), in.OrderID),
				GroupID:   in.DriverID,
				Longitude: in.Longitude,
				Latitude:  in.Latitude,
				Timestamp: in.Timestamp,
				MaxGap:    constant.OrderTrackMaxGap,
				MaxFuture: constant.OrderTrackMaxFuture,
				MaxSpeed:  constant.OrderTrackMaxSpeed,
				TTL:       constant.OrderTrackTTL,
			}); err != nil {
				return
			}
		}
	}

	return &dto.OrderTrackOut{}, nil
}
