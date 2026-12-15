package order

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/errcode"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// TrackFinish 订单轨迹结束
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
//   - out.DrivingMileage: 行驶里程；单位：米
//   - out.Longitude: 经度
//   - out.Latitude: 纬度
//   - out.Timestamp: 时间戳；单位：毫秒
//   - err: 错误
func (o *Order) TrackFinish(ctx context.Context, in *dto.OrderTrackFinishIn) (out *dto.OrderTrackFinishOut, err error) {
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
		Finished:  true,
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
		if !orderTrackRecoveryOut.IsReady {
			err = errcode.ErrOperationFailed
			return
		}

		luaTrackSaveOut, err = service.Lua().TrackSave(ctx, &dto.LuaTrackSaveIn{
			Key:       fmt.Sprintf(constant.OrderTrackKeyFormat, g.Server().GetName(), in.OrderID),
			GroupID:   in.DriverID,
			Longitude: in.Longitude,
			Latitude:  in.Latitude,
			Timestamp: in.Timestamp,
			MaxGap:    constant.OrderTrackMaxGap,
			MaxFuture: constant.OrderTrackMaxFuture,
			MaxSpeed:  constant.OrderTrackMaxSpeed,
			TTL:       constant.OrderTrackTTL,
			Finished:  true,
		})
		if err != nil {
			return
		}
	}
	if luaTrackSaveOut.FinishedSnapshot == nil {
		err = errcode.ErrOperationFailed
		return
	}

	return &dto.OrderTrackFinishOut{
		DrivingMileage: luaTrackSaveOut.FinishedSnapshot.Mileage,
		Longitude:      luaTrackSaveOut.FinishedSnapshot.Longitude,
		Latitude:       luaTrackSaveOut.FinishedSnapshot.Latitude,
		Timestamp:      luaTrackSaveOut.FinishedSnapshot.Timestamp,
	}, nil
}
