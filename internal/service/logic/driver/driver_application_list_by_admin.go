package driver

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/gtime"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// ApplicationListByAdmin 司机入驻申请列表
//
// 参数:
//   - ctx: 上下文
//   - in.StartAt: 开始时间
//   - in.EndAt: 结束时间
//   - in.Keyword: 申请编号/名称
//   - in.RegionID: 区域编号
//   - in.Status: 状态；REVIEWING=审核中，APPROVED=已通过，REJECTED=已驳回
//   - in.PageNo: 页码
//   - in.PageSize: 每页条数
//
// 返回:
//   - out.List: 列表
//   - out.TotalCount: 总数
//   - err: 错误
func (d *Driver) ApplicationListByAdmin(ctx context.Context, in *dto.DriverApplicationListByAdminIn) (out *dto.DriverApplicationListByAdminOut, err error) {
	condition := gdb.Map{}
	if !in.StartAt.IsZero() && !in.EndAt.IsZero() {
		condition[model.WhereBetween(dao.DriverApplication.CreatedAt)] = []*gtime.Time{in.StartAt.StartOfDay(), in.EndAt.EndOfDay()}
	}
	if in.RegionID != "" {
		condition[dao.DriverApplication.RegionId] = in.RegionID
	}
	if in.Status != "" {
		condition[dao.DriverApplication.Status] = in.Status
	}

	conditionOr := gdb.Map{}
	if in.Keyword != "" {
		keyword := "%" + in.Keyword + "%"
		conditionOr[model.WhereLike(dao.DriverApplication.ApplicationId)] = keyword
		conditionOr[model.WhereLike(dao.DriverApplication.Name)] = keyword
	}

	entities, totalCount, err := model.FindList[po.DriverApplication](ctx, dao.DriverApplication, model.WithFields(
		dao.DriverApplication.ApplicationId, dao.DriverApplication.RegionId, dao.DriverApplication.Name, dao.DriverApplication.Gender, dao.DriverApplication.Status, dao.DriverApplication.RejectReason, dao.DriverApplication.CreatedAt,
	), model.WithCondition(condition), model.WithConditionOr(conditionOr), model.WithOrder(
		dao.DriverApplication.CreatedAt, model.Desc,
	), model.WithOrder(
		dao.DriverApplication.Id, model.Desc,
	), model.WithPage(in.PageNo), model.WithLimit(in.PageSize))
	if err != nil {
		return
	}

	list := make([]*dto.DriverApplicationItemByAdmin, len(entities))
	for i, entity := range entities {
		regionInfoOut, svcErr := service.Region().InfoOrNil(ctx, &dto.RegionInfoIn{
			RegionID: entity.RegionId,
		})
		if svcErr != nil {
			err = svcErr
			return
		}

		regionName := ""
		if regionInfoOut != nil {
			regionName = regionInfoOut.RegionName
		}

		list[i] = &dto.DriverApplicationItemByAdmin{
			ApplicationID: entity.ApplicationId,
			RegionName:    regionName,
			Name:          entity.Name,
			Gender:        entity.Gender,
			Status:        entity.Status,
			RejectReason:  entity.RejectReason,
			CreatedAt:     entity.CreatedAt,
		}
	}

	return &dto.DriverApplicationListByAdminOut{
		List:       list,
		TotalCount: totalCount,
	}, nil
}
