package order

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service/dto"
)

// LogList 订单日志列表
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
func (o *Order) LogList(ctx context.Context, in *dto.OrderLogListIn) (out *dto.OrderLogListOut, err error) {
	entities, totalCount, err := model.FindList[po.OrderLog](ctx, dao.OrderLog, model.WithFields(
		dao.OrderLog.OperatorId, dao.OrderLog.OperatorType, dao.OrderLog.OperatorName, dao.OrderLog.Content, dao.OrderLog.Longitude, dao.OrderLog.Latitude, dao.OrderLog.CreatedAt,
	), model.WithCondition(gdb.Map{
		dao.OrderLog.OrderId: in.OrderID,
	}), model.WithOrder(
		dao.OrderLog.CreatedAt, model.Asc,
	), model.WithOrder(
		dao.OrderLog.Id, model.Asc,
	), model.WithPage(in.PageNo), model.WithLimit(in.PageSize))
	if err != nil {
		return
	}

	list := make([]*dto.OrderLogItem, len(entities))
	for i, entity := range entities {
		list[i] = &dto.OrderLogItem{
			OperatorID:   entity.OperatorId,
			OperatorType: entity.OperatorType,
			OperatorName: entity.OperatorName,
			Content:      entity.Content,
			Longitude:    entity.Longitude,
			Latitude:     entity.Latitude,
			CreatedAt:    entity.CreatedAt,
		}
	}

	return &dto.OrderLogListOut{
		List:       list,
		TotalCount: totalCount,
	}, nil
}
