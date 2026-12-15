package order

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

// TrackSync 同步订单轨迹
//
// 参数:
//   - ctx: 上下文
//   - in.OrderID: 订单编号
//
// 返回:
//   - out.Status: 状态；true=同步完成，false=同步未完成
//   - err: 错误
func (o *Order) TrackSync(ctx context.Context, in *dto.OrderTrackSyncIn) (out *dto.OrderTrackSyncOut, err error) {
	if gdb.TXFromCtx(ctx, dao.OrderTrack.Group()) != nil {
		err = errcode.New(errcode.ErrOperationFailed, "同步订单轨迹不能在事务中进行")
		return
	}

	key := g.Server().GetName() + ":" + constant.OrderTrackKey + ":{" + in.OrderID + "}:points"

	value, err := g.Redis().Do(ctx, "ZRANGE", key, "-inf", "+inf", "BYSCORE", "LIMIT", 0, constant.OrderTrackSyncLimit+1)
	if err != nil {
		return
	}

	list := value.Vars()
	status := len(list) <= constant.OrderTrackSyncLimit
	if !status {
		list = list[:constant.OrderTrackSyncLimit]
	}
	rows := make([]*do.OrderTrack, 0, len(list))
	checkpoint := (*dto.OrderTrackSyncPoint)(nil)
	points := make([]any, len(list))

	for i, item := range list {
		points[i] = item.Val()
		point := &dto.OrderTrackSyncPoint{}
		if item.Scan(point) != nil {
			g.Log().Errorf(ctx, "order track point unparsable, order id: %s", in.OrderID)
			continue
		}
		if point.Timestamp <= 0 {
			g.Log().Errorf(ctx, "order track point timestamp invalid, order id: %s", in.OrderID)
			continue
		}
		if checkpoint == nil || point.Timestamp > checkpoint.Timestamp {
			checkpoint = point
		}
		rows = append(rows, &do.OrderTrack{
			OrderId:   in.OrderID,
			Longitude: point.Longitude,
			Latitude:  point.Latitude,
			Distance:  point.Distance,
			Timestamp: point.Timestamp,
		})
	}

	if len(rows) > 0 {
		if err = model.Transaction[po.OrderTrack](ctx, dao.OrderTrack, func(ctx context.Context, tx gdb.TX) (err error) {
			_, err = tx.InsertIgnore(dao.OrderTrack.Table(), rows, constant.OrderTrackSyncLimit)
			return
		}); err != nil {
			return
		}
	}

	if checkpoint != nil {
		if _, err = service.Lua().TrackCheckpoint(ctx, &dto.LuaTraceCheckpointIn{
			Key:       fmt.Sprintf(constant.OrderTrackKeyFormat, g.Server().GetName(), in.OrderID),
			Mileage:   checkpoint.DrivingMileage,
			Longitude: checkpoint.Longitude,
			Latitude:  checkpoint.Latitude,
			Timestamp: checkpoint.Timestamp,
			TTL:       constant.OrderTrackTTL,
		}); err != nil {
			return
		}
	}

	if len(points) > 0 {
		if _, err = g.Redis().Do(ctx, "ZREM", append([]any{key}, points...)...); err != nil {
			return
		}
	}

	return &dto.OrderTrackSyncOut{
		Status: status,
	}, nil
}
