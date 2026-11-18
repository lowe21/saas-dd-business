package driver

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service/dto"
)

// ApplicationLog 司机入驻申请日志
//
// 参数:
//   - ctx: 上下文
//   - in.ApplicationID: 申请编号
//
// 返回:
//   - out.List: 列表
//   - err: 错误
func (d *Driver) ApplicationLog(ctx context.Context, in *dto.DriverApplicationLogIn) (out *dto.DriverApplicationLogOut, err error) {
	driverApplicationLogEntities, err := model.FindAll[po.DriverApplicationLog](ctx, dao.DriverApplicationLog, model.WithCondition(gdb.Map{
		dao.DriverApplicationLog.ApplicationId: in.ApplicationID,
	}), model.WithOrder(
		dao.DriverApplicationLog.Id, model.Desc,
	))
	if err != nil {
		return
	}

	list := make([]*dto.DriverApplicationLogItem, len(driverApplicationLogEntities))
	for i, driverApplicationLogEntity := range driverApplicationLogEntities {
		list[i] = &dto.DriverApplicationLogItem{
			OperatorID:   driverApplicationLogEntity.OperatorId,
			OperatorType: driverApplicationLogEntity.OperatorType,
			OperatorName: driverApplicationLogEntity.OperatorName,
			Title:        driverApplicationLogEntity.Title,
			Content:      driverApplicationLogEntity.Content,
			CreatedAt:    driverApplicationLogEntity.CreatedAt,
		}
	}

	return &dto.DriverApplicationLogOut{
		List: list,
	}, nil
}
