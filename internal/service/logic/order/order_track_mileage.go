package order

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// TrackMileage 订单轨迹里程
//
// 参数:
//   - ctx: 上下文
//   - in.OrderID: 订单编号
//   - in.DrivingAt: 行驶时间
//   - in.Now: 当前时间
//
// 返回:
//   - out.DrivingMileage: 行驶里程；单位：米
//   - err: 错误
func (o *Order) TrackMileage(ctx context.Context, in *dto.OrderTrackMileageIn) (out *dto.OrderTrackMileageOut, err error) {
	defer func() {
		if err == nil && out == nil {
			out = &dto.OrderTrackMileageOut{}
		}
	}()

	if in.DrivingAt.IsZero() || in.Now.Before(in.DrivingAt) {
		return
	}

	luaTrackMileageOut, err := service.Lua().TrackMileage(ctx, &dto.LuaTrackMileageIn{
		Key:     fmt.Sprintf(constant.OrderTrackKeyFormat, g.Server().GetName(), in.OrderID),
		StartAt: in.DrivingAt,
		EndAt:   in.Now,
	})
	if err != nil {
		return
	}

	drivingMileage := luaTrackMileageOut.Mileage
	if !luaTrackMileageOut.Status {
		distance, modErr := model.Sum[po.OrderTrack](ctx, dao.OrderTrack, model.WithCondition(gdb.Map{
			dao.OrderTrack.OrderId:                   in.OrderID,
			model.WhereGTE(dao.OrderTrack.Timestamp): in.DrivingAt.TimestampMilli(),
			model.WhereLTE(dao.OrderTrack.Timestamp): in.Now.TimestampMilli(),
		}), model.WithColumn(dao.OrderTrack.Distance))
		if modErr != nil {
			err = modErr
			return
		}
		drivingMileage = max(drivingMileage, distance)
	}

	return &dto.OrderTrackMileageOut{
		DrivingMileage: drivingMileage,
	}, nil
}
