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

// TrackSync 订单轨迹同步
//
// 参数:
//   - ctx: 上下文
//   - in.OrderID: 订单编号
//
// 返回:
//   - out.Status: 状态
//   - err: 错误
func (o *Order) TrackSync(ctx context.Context, in *dto.OrderTrackSyncIn) (out *dto.OrderTrackSyncOut, err error) {
	if gdb.TXFromCtx(ctx, dao.OrderTrack.Group()) != nil {
		err = errcode.New(errcode.ErrOperationFailed, "同步订单轨迹不能在事务中进行")
		return
	}

	luaTrackPointsOut, err := service.Lua().TrackPoints(ctx, &dto.LuaTrackPointsIn{
		Key:   fmt.Sprintf(constant.OrderTrackKeyFormat, g.Server().GetName(), in.OrderID),
		Limit: constant.OrderTrackSyncLimit + 1,
	})
	if err != nil {
		return
	}

	points := luaTrackPointsOut.Points
	status := len(points) <= constant.OrderTrackSyncLimit
	if !status {
		points = points[:constant.OrderTrackSyncLimit]
	}
	data := make([]*do.OrderTrack, 0, len(points))
	checkpoint := (*dto.LuaTrackPoint)(nil)
	raws := make([]string, len(points))

	for i, point := range points {
		if !point.Parsed || point.Timestamp <= 0 {
			g.Log().Errorf(ctx, "order track point unparsable or timestamp invalid, order id: %s", in.OrderID)
		} else {
			data = append(data, &do.OrderTrack{
				OrderId:   in.OrderID,
				Longitude: point.Longitude,
				Latitude:  point.Latitude,
				Distance:  point.Distance,
				Timestamp: point.Timestamp,
			})
			if checkpoint == nil || point.Timestamp > checkpoint.Timestamp {
				checkpoint = point
			}
		}
		raws[i] = point.Raw
	}

	if len(data) > 0 {
		if err = model.Transaction[po.OrderTrack](ctx, dao.OrderTrack, func(ctx context.Context, tx gdb.TX) (err error) {
			_, err = tx.InsertIgnore(dao.OrderTrack.Table(), data, constant.OrderTrackSyncLimit)
			return
		}); err != nil {
			return
		}
	}

	if checkpoint != nil {
		if _, err = service.Lua().TrackCheckpoint(ctx, &dto.LuaTraceCheckpointIn{
			Key:       fmt.Sprintf(constant.OrderTrackKeyFormat, g.Server().GetName(), in.OrderID),
			Mileage:   checkpoint.Mileage,
			Longitude: checkpoint.Longitude,
			Latitude:  checkpoint.Latitude,
			Timestamp: checkpoint.Timestamp,
			TTL:       constant.OrderTrackTTL,
		}); err != nil {
			return
		}
	}

	if len(raws) > 0 {
		if _, err = service.Lua().TrackPointsRemove(ctx, &dto.LuaTrackPointsRemoveIn{
			Key:  fmt.Sprintf(constant.OrderTrackKeyFormat, g.Server().GetName(), in.OrderID),
			Raws: raws,
		}); err != nil {
			return
		}
	}

	return &dto.OrderTrackSyncOut{
		Status: status,
	}, nil
}
