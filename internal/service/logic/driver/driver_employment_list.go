package driver

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/util/gconv"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service/dto"
)

// EmploymentList 司机用工列表
//
// 参数:
//   - ctx: 上下文
//   - in.RegionID: 区域编号
//
// 返回:
//   - out.List: 列表
//   - err: 错误
func (d *Driver) EmploymentList(ctx context.Context, in *dto.DriverEmploymentListIn) (out *dto.DriverEmploymentListOut, err error) {
	entities, err := model.FindAll[po.DriverEmployment](ctx, dao.DriverEmployment, model.WithFields(
		dao.DriverEmployment.EmploymentId, dao.DriverEmployment.EmploymentType, dao.DriverEmployment.MonthlyFee, dao.DriverEmployment.CommissionRatio, dao.DriverEmployment.CommissionFee, dao.DriverEmployment.Status, dao.DriverEmployment.Version,
	), model.WithCondition(gdb.Map{
		dao.DriverEmployment.RegionId: in.RegionID,
	}), model.WithOrder(
		dao.DriverEmployment.EmploymentType, model.Asc,
	))
	if err != nil {
		return
	}

	list := make([]*dto.DriverEmploymentItem, len(entities))
	for i, entity := range entities {
		list[i] = &dto.DriverEmploymentItem{
			EmploymentID:    entity.EmploymentId,
			EmploymentType:  entity.EmploymentType,
			MonthlyFee:      entity.MonthlyFee,
			CommissionRatio: entity.CommissionRatio,
			CommissionFee:   entity.CommissionFee,
			Status:          gconv.Bool(entity.Status),
			Version:         entity.Version,
		}
	}

	return &dto.DriverEmploymentListOut{
		List: list,
	}, nil
}
