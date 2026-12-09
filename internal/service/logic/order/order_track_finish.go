package order

import (
	"context"

	"github.com/gogf/gf/v2/os/gtime"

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
	orderTrackSaveOut, err := service.Order().TrackSave(ctx, &dto.OrderTrackSaveIn{
		OrderID:   in.OrderID,
		DriverID:  in.DriverID,
		Longitude: in.Longitude,
		Latitude:  in.Latitude,
		Timestamp: in.Timestamp,
		Finish:    true,
	})
	if err != nil {
		return
	}
	if orderTrackSaveOut.Status == constant.OrderTrackStatusNeedRecovery {
		orderTrackRecoveryOut, svcErr := service.Order().TrackRecovery(ctx, &dto.OrderTrackRecoveryIn{
			OrderID:    in.OrderID,
			DriverID:   in.DriverID,
			Longitude:  in.Longitude,
			Latitude:   in.Latitude,
			Timestamp:  in.Timestamp,
			RecoveryAt: gtime.NewFromTimeStamp(orderTrackSaveOut.RecoveryTimestamp),
		})
		if svcErr != nil {
			err = svcErr
			return
		}
		if !orderTrackRecoveryOut.IsReady {
			err = errcode.ErrOperationFailed
			return
		}

		orderTrackSaveOut, err = service.Order().TrackSave(ctx, &dto.OrderTrackSaveIn{
			OrderID:   in.OrderID,
			DriverID:  in.DriverID,
			Longitude: in.Longitude,
			Latitude:  in.Latitude,
			Timestamp: in.Timestamp,
			Finish:    true,
		})
		if err != nil {
			return
		}
	}

	if orderTrackSaveOut.FinalizedSnapshot == nil {
		err = errcode.ErrOperationFailed
		return
	}

	return &dto.OrderTrackFinishOut{
		DrivingMileage: orderTrackSaveOut.FinalizedSnapshot.DrivingMileage,
		Longitude:      orderTrackSaveOut.FinalizedSnapshot.Longitude,
		Latitude:       orderTrackSaveOut.FinalizedSnapshot.Latitude,
		Timestamp:      orderTrackSaveOut.FinalizedSnapshot.Timestamp,
	}, nil
}
