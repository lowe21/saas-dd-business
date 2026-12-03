package order

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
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

	if in.DrivingAt.IsZero() {
		return
	}

	stateKey := g.Server().GetName() + ":" + constant.OrderTrackKey + ":{" + in.OrderID + "}:state"
	drivingMileage := 0.00

	value, err := g.Redis().HGet(ctx, stateKey, "driving_mileage")
	if err != nil {
		return
	}
	if value.String() != "" {
		drivingMileage = value.Float64()
	} else {
		drivingMileage, err = model.Sum[po.OrderTrack](ctx, dao.OrderTrack, model.WithCondition(gdb.Map{
			dao.OrderTrack.OrderId:                   in.OrderID,
			model.WhereGTE(dao.OrderTrack.Timestamp): in.DrivingAt.TimestampMilli(),
			model.WhereLTE(dao.OrderTrack.Timestamp): in.Now.TimestampMilli(),
		}), model.WithColumn(dao.OrderTrack.Distance))
		if err != nil {
			return
		}
	}

	return &dto.OrderTrackMileageOut{
		DrivingMileage: drivingMileage,
	}, nil
}
