package order

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"

	"github.com/lowe21/lxv/pkg/model"
	"github.com/lowe21/lxv/pkg/redsync"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/do"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service/dto"
)

// TrackSync 同步订单轨迹
//
// 参数:
//   - ctx: 上下文
//   - in.OrderID: 订单编号
//
// 返回:
// - out: 无
// - err: 错误
func (o *Order) TrackSync(ctx context.Context, in *dto.OrderTrackSyncIn) (out *dto.OrderTrackSyncOut, err error) {
	mutex := redsync.Mutex(constant.OrderTrackKey + ":sync:" + in.OrderID)
	if ctx, err = mutex.Lock(ctx); err != nil {
		return
	}
	defer func() {
		_ = mutex.Unlock(context.WithoutCancel(ctx))
	}()

	entities, err := model.FindAll[po.OrderTrack](ctx, dao.OrderTrack, model.WithFields(
		dao.OrderTrack.Timestamp,
	), model.WithCondition(gdb.Map{
		dao.OrderTrack.OrderId: in.OrderID,
	}), model.WithOrder(
		dao.OrderTrack.Timestamp, model.Desc,
	), model.WithLimit(1))
	if err != nil {
		return
	}

	pointsKey := g.Server().GetName() + ":" + constant.OrderTrackKey + ":{" + in.OrderID + "}:points"
	lastTimestamp := int64(0)
	start := "-inf"
	if len(entities) > 0 {
		lastTimestamp = entities[0].Timestamp
		start = "(" + gconv.String(lastTimestamp)
	}

	result, err := g.Redis().Do(ctx, "ZRANGE", pointsKey, start, "+inf", "BYSCORE", "LIMIT", 0, constant.OrderTrackSyncLimit+1)
	if err != nil {
		return
	}

	points := result.Vars()
	hasMore := len(points) > constant.OrderTrackSyncLimit
	if hasMore {
		points = points[:constant.OrderTrackSyncLimit]
	}
	invalidPoints := make([]any, 0, len(points))

	rows := make([]*do.OrderTrack, 0, len(points))
	for _, value := range points {
		data := &do.OrderTrack{
			OrderId: in.OrderID,
		}
		if value.Scan(data) != nil {
			invalidPoints = append(invalidPoints, value.String())
			continue
		}

		timestamp := gconv.Int64(data.Timestamp)
		if timestamp <= 0 {
			invalidPoints = append(invalidPoints, value.String())
			continue
		}

		if timestamp > lastTimestamp {
			lastTimestamp = timestamp
			rows = append(rows, data)
		}
	}

	if len(rows) > 0 {
		if err = model.Transaction[po.OrderTrack](ctx, dao.OrderTrack, func(ctx context.Context, tx gdb.TX) (err error) {
			_, err = tx.InsertIgnore(dao.OrderTrack.Table(), rows, constant.OrderTrackSyncLimit)
			return
		}); err != nil {
			return
		}
	}

	if lastTimestamp > 0 {
		if _, err = g.Redis().ZRemRangeByScore(ctx, pointsKey, "-inf", gconv.String(lastTimestamp)); err != nil {
			return
		}
	}

	if len(invalidPoints) > 0 {
		if _, err = g.Redis().ZRem(ctx, pointsKey, invalidPoints[0], invalidPoints[1:]...); err != nil {
			return
		}
		g.Log().Errorf(ctx, "order track point unparsable and dropped, order id: %s", in.OrderID)
	}

	return &dto.OrderTrackSyncOut{
		HasMore: hasMore,
	}, nil
}
