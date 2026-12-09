package order

import (
	"context"

	"github.com/gogf/gf/v2/os/gtime"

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
	orderTrackSaveOut, err := service.Order().TrackSave(ctx, &dto.OrderTrackSaveIn{
		OrderID:   in.OrderID,
		DriverID:  in.DriverID,
		Longitude: in.Longitude,
		Latitude:  in.Latitude,
		Timestamp: in.Timestamp,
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
		if orderTrackRecoveryOut.IsReady {
			if _, err = service.Order().TrackSave(ctx, &dto.OrderTrackSaveIn{
				OrderID:   in.OrderID,
				DriverID:  in.DriverID,
				Longitude: in.Longitude,
				Latitude:  in.Latitude,
				Timestamp: in.Timestamp,
			}); err != nil {
				return
			}
		}
	}

	return &dto.OrderTrackOut{}, nil
}
