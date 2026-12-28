package order

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service/dto"
)

// TrackList 订单轨迹列表
//
// 参数:
//   - ctx: 上下文
//   - in.OrderID: 订单编号
//   - in.PageNo: 页码
//   - in.PageSize: 每页条数
//
// 返回:
//   - out.List: 列表
//   - out.TotalCount: 总数
//   - err: 错误
func (o *Order) TrackList(ctx context.Context, in *dto.OrderTrackListIn) (out *dto.OrderTrackListOut, err error) {
	entities, totalCount, err := model.FindList[po.OrderTrack](ctx, dao.OrderTrack, model.WithFields(
		dao.OrderTrack.Longitude, dao.OrderTrack.Latitude, dao.OrderTrack.Distance, dao.OrderTrack.Timestamp,
	), model.WithCondition(gdb.Map{
		dao.OrderTrack.OrderId: in.OrderID,
	}), model.WithOrder(
		dao.OrderTrack.Timestamp, model.Asc,
	), model.WithOrder(
		dao.OrderTrack.Id, model.Asc,
	), model.WithPage(in.PageNo), model.WithLimit(in.PageSize))
	if err != nil {
		return
	}

	list := make([]*dto.OrderTrackItem, len(entities))
	for i, entity := range entities {
		list[i] = &dto.OrderTrackItem{
			Longitude: entity.Longitude,
			Latitude:  entity.Latitude,
			Distance:  entity.Distance,
			Timestamp: entity.Timestamp,
		}
	}

	return &dto.OrderTrackListOut{
		List:       list,
		TotalCount: totalCount,
	}, nil
}
