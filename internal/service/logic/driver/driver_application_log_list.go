package driver

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service/dto"
)

// ApplicationLogList 司机入驻申请日志列表
//
// 参数:
//   - ctx: 上下文
//   - in.ApplicationID: 申请编号
//
// 返回:
//   - out.List: 列表
//   - err: 错误
func (d *Driver) ApplicationLogList(ctx context.Context, in *dto.DriverApplicationLogListIn) (out *dto.DriverApplicationLogListOut, err error) {
	entities, err := model.FindAll[po.DriverApplicationLog](ctx, dao.DriverApplicationLog, model.WithFields(
		dao.DriverApplicationLog.OperatorId, dao.DriverApplicationLog.OperatorType, dao.DriverApplicationLog.OperatorName, dao.DriverApplicationLog.Title, dao.DriverApplicationLog.Content, dao.DriverApplicationLog.CreatedAt,
	), model.WithCondition(gdb.Map{
		dao.DriverApplicationLog.ApplicationId: in.ApplicationID,
	}), model.WithOrder(
		dao.DriverApplicationLog.CreatedAt, model.Asc,
	), model.WithOrder(
		dao.DriverApplicationLog.Id, model.Asc,
	))
	if err != nil {
		return
	}

	list := make([]*dto.DriverApplicationLogItem, len(entities))
	for i, entity := range entities {
		list[i] = &dto.DriverApplicationLogItem{
			OperatorID:   entity.OperatorId,
			OperatorType: entity.OperatorType,
			OperatorName: entity.OperatorName,
			Title:        entity.Title,
			Content:      entity.Content,
			CreatedAt:    entity.CreatedAt,
		}
	}

	return &dto.DriverApplicationLogListOut{
		List: list,
	}, nil
}
