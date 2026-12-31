package driver

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service/dto"
)

// AccountLogList 司机账户日志列表
//
// 参数:
//   - ctx: 上下文
//   - in.DriverID: 司机编号
//   - in.PageNo: 页码
//   - in.PageSize: 每页条数
//
// 返回:
//   - out.List: 列表
//   - out.TotalCount: 总数
//   - err: 错误
func (d *Driver) AccountLogList(ctx context.Context, in *dto.DriverAccountLogListIn) (out *dto.DriverAccountLogListOut, err error) {
	entities, totalCount, err := model.FindList[po.DriverAccountLog](ctx, dao.DriverAccountLog, model.WithFields(
		dao.DriverAccountLog.OperatorId, dao.DriverAccountLog.OperatorType, dao.DriverAccountLog.OperatorName, dao.DriverAccountLog.Type, dao.DriverAccountLog.Amount, dao.DriverAccountLog.Describe, dao.DriverAccountLog.RelatedId, dao.DriverAccountLog.CreatedAt,
	), model.WithCondition(gdb.Map{
		dao.DriverAccountLog.DriverId: in.DriverID,
	}), model.WithOrder(
		dao.DriverAccountLog.CreatedAt, model.Asc,
	), model.WithOrder(
		dao.DriverAccountLog.Id, model.Asc,
	), model.WithPage(in.PageNo), model.WithLimit(in.PageSize))
	if err != nil {
		return
	}

	list := make([]*dto.DriverAccountLogItem, len(entities))
	for i, entity := range entities {
		list[i] = &dto.DriverAccountLogItem{
			OperatorID:   entity.OperatorId,
			OperatorType: entity.OperatorType,
			OperatorName: entity.OperatorName,
			Type:         entity.Type,
			Amount:       entity.Amount,
			Describe:     entity.Describe,
			RelatedID:    entity.RelatedId,
			CreatedAt:    entity.CreatedAt,
		}
	}

	return &dto.DriverAccountLogListOut{
		List:       list,
		TotalCount: totalCount,
	}, nil
}
