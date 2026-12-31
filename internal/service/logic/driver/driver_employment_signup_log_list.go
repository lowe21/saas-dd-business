package driver

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service/dto"
)

// EmploymentSignupLogList 司机用工签约日志列表
//
// 参数:
//   - ctx: 上下文
//   - in.DriverID: 司机编号
//   - in.RegionID: 区域编号
//   - in.PageNo: 页码
//   - in.PageSize: 每页条数
//
// 返回:
//   - out.List: 列表
//   - out.TotalCount: 总数
//   - err: 错误
func (d *Driver) EmploymentSignupLogList(ctx context.Context, in *dto.DriverEmploymentSignupLogListIn) (out *dto.DriverEmploymentSignupLogListOut, err error) {
	entities, totalCount, err := model.FindList[po.DriverEmploymentSignupLog](ctx, dao.DriverEmploymentSignupLog, model.WithFields(
		dao.DriverEmploymentSignupLog.OperatorId, dao.DriverEmploymentSignupLog.OperatorType, dao.DriverEmploymentSignupLog.Content, dao.DriverEmploymentSignupLog.CreatedAt,
	), model.WithCondition(gdb.Map{
		dao.DriverEmploymentSignupLog.DriverId: in.DriverID,
		dao.DriverEmploymentSignupLog.RegionId: in.RegionID,
	}), model.WithOrder(
		dao.DriverEmploymentSignupLog.CreatedAt, model.Asc,
	), model.WithOrder(
		dao.DriverEmploymentSignupLog.Id, model.Asc,
	), model.WithPage(in.PageNo), model.WithLimit(in.PageSize))
	if err != nil {
		return
	}

	list := make([]*dto.DriverEmploymentSignupLogItem, len(entities))
	for i, entity := range entities {
		list[i] = &dto.DriverEmploymentSignupLogItem{
			OperatorID:   entity.OperatorId,
			OperatorType: entity.OperatorType,
			Content:      entity.Content,
			CreatedAt:    entity.CreatedAt,
		}
	}

	return &dto.DriverEmploymentSignupLogListOut{
		List:       list,
		TotalCount: totalCount,
	}, nil
}
