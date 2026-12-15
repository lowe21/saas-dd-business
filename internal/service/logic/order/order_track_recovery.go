package order

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// TrackRecovery 恢复订单轨迹
//
// 参数:
//   - ctx: 上下文
//   - in.OrderID: 订单编号
//   - in.DriverID: 司机编号
//   - in.Longitude: 经度
//   - in.Latitude: 纬度
//   - in.Timestamp: 时间戳；单位：毫秒
//   - in.RecoveryAt: 恢复时间
//
// 返回:
//   - out.IsReady: 是否就绪；true=是，false=否
//   - err: 错误
func (o *Order) TrackRecovery(ctx context.Context, in *dto.OrderTrackRecoveryIn) (out *dto.OrderTrackRecoveryOut, err error) {
	defer func() {
		if err == nil && out == nil {
			out = &dto.OrderTrackRecoveryOut{}
		}
	}()

	orderInfoOut, err := service.Order().InfoOrNil(ctx, &dto.OrderInfoIn{
		OrderID: in.OrderID,
	})
	if err != nil || orderInfoOut == nil {
		return
	}
	if orderInfoOut.DriverID != in.DriverID || orderInfoOut.Status != constant.OrderStatusDriving || orderInfoOut.DrivingAt.IsZero() {
		return
	}

	drivingTimestamp := orderInfoOut.DrivingAt.TimestampMilli()
	recoveryTimestamp := in.RecoveryAt.TimestampMilli()
	if recoveryTimestamp < drivingTimestamp {
		return
	}

	drivingMileage := float64(0)
	lastLongitude := float64(0)
	lastLatitude := float64(0)
	lastTimestamp := int64(0)

	if err = model.Transaction[po.OrderTrack](ctx, dao.OrderTrack, func(ctx context.Context, _ gdb.TX) (err error) {
		drivingMileage, err = model.Sum[po.OrderTrack](ctx, dao.OrderTrack, model.WithCondition(gdb.Map{
			dao.OrderTrack.OrderId:                   in.OrderID,
			model.WhereGTE(dao.OrderTrack.Timestamp): drivingTimestamp,
			model.WhereLTE(dao.OrderTrack.Timestamp): recoveryTimestamp,
		}), model.WithColumn(dao.OrderTrack.Distance))
		if err != nil {
			return
		}

		entities, err := model.FindAll[po.OrderTrack](ctx, dao.OrderTrack, model.WithFields(
			dao.OrderTrack.Longitude, dao.OrderTrack.Latitude, dao.OrderTrack.Timestamp,
		), model.WithCondition(gdb.Map{
			dao.OrderTrack.OrderId:                   in.OrderID,
			model.WhereGTE(dao.OrderTrack.Timestamp): drivingTimestamp,
			model.WhereLTE(dao.OrderTrack.Timestamp): recoveryTimestamp,
		}), model.WithOrder(
			dao.OrderTrack.Timestamp, model.Desc,
		), model.WithLimit(1))
		if err != nil {
			return
		}
		if len(entities) > 0 {
			lastLongitude = entities[0].Longitude
			lastLatitude = entities[0].Latitude
			lastTimestamp = entities[0].Timestamp
		}
		return
	}); err != nil {
		return
	}

	if _, err = service.Lua().TrackRecovery(ctx, &dto.LuaTrackRecoveryIn{
		Key:           fmt.Sprintf(constant.OrderTrackKeyFormat, g.Server().GetName(), in.OrderID),
		GroupID:       in.DriverID,
		Mileage:       drivingMileage,
		FirstAt:       orderInfoOut.DrivingAt,
		LastLongitude: lastLongitude,
		LastLatitude:  lastLatitude,
		LastAt:        gtime.NewFromTimeStamp(lastTimestamp),
		RecoveryAt:    in.RecoveryAt,
		TTL:           constant.OrderTrackTTL,
	}); err != nil {
		return
	}

	return &dto.OrderTrackRecoveryOut{
		IsReady: true,
	}, nil
}
