package driver

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/gtime"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// ListByAdmin 司机列表
//
// 参数:
//   - ctx: 上下文
//   - in.StartAt: 开始时间
//   - in.EndAt: 结束时间
//   - in.Keyword: 司机编号/手机号码/名称
//   - in.RegionID: 区域编号
//   - in.EmploymentType: 用工类型；FULL_TIME=全职，PART_TIME=兼职
//   - in.EmploymentSignupStatus: 用工签约状态；SIGNED=已签约，UNSIGNED=未签约，EXPIRED=已过期
//   - in.Status: 状态；UNJOINED=未入驻，NORMAL=正常，DISABLED=已禁用
//   - in.PageNo: 页码
//   - in.PageSize: 每页条数
//
// 返回:
//   - out.List: 列表
//   - out.TotalCount: 总数
//   - err: 错误
func (d *Driver) ListByAdmin(ctx context.Context, in *dto.DriverListByAdminIn) (out *dto.DriverListByAdminOut, err error) {
	now := gtime.Now()

	condition := gdb.Map{}
	if !in.StartAt.IsZero() && !in.EndAt.IsZero() {
		condition[model.WhereBetween(model.Field(dao.Driver.Table(), dao.Driver.CreatedAt))] = []*gtime.Time{in.StartAt.StartOfDay(), in.EndAt.EndOfDay()}
	}
	if in.RegionID != "" {
		condition[model.Field(dao.DriverRegion.Table(), dao.DriverRegion.RegionId)] = in.RegionID
	}
	if in.EmploymentType != "" {
		condition[model.Field(dao.DriverEmploymentSignup.Table(), dao.DriverEmploymentSignup.EmploymentType)] = in.EmploymentType
	}
	if in.EmploymentSignupStatus != "" {
		switch in.EmploymentSignupStatus {
		case constant.DriverEmploymentSignupStatusSigned:
			condition[model.WhereGT(model.Field(dao.DriverEmploymentSignup.Table(), dao.DriverEmploymentSignup.ExpiredAt))] = now
		case constant.DriverEmploymentSignupStatusUnsigned:
			condition[model.WhereIsNull(model.Field(dao.DriverEmploymentSignup.Table(), dao.DriverEmploymentSignup.ExpiredAt))] = nil
		case constant.DriverEmploymentSignupStatusExpired:
			condition[model.WhereLTE(model.Field(dao.DriverEmploymentSignup.Table(), dao.DriverEmploymentSignup.ExpiredAt))] = now
		}
	}
	if in.Status != "" {
		condition[model.Field(dao.Driver.Table(), dao.Driver.Status)] = in.Status
	}

	conditionOr := gdb.Map{}
	if in.Keyword != "" {
		keyword := "%" + in.Keyword + "%"
		conditionOr[model.WhereLike(model.Field(dao.Driver.Table(), dao.Driver.DriverId))] = keyword
		conditionOr[model.WhereLike(model.Field(dao.Driver.Table(), dao.Driver.PhoneNumber))] = keyword
		conditionOr[model.WhereLike(model.Field(dao.Driver.Table(), dao.Driver.Name))] = keyword
	}

	options := []model.Option{
		model.WithLeftJoin(dao.DriverRegion.Table(), model.OnEqual(
			model.Field(dao.DriverRegion.Table(), dao.DriverRegion.DriverId),
			model.Field(dao.Driver.Table(), dao.Driver.DriverId),
		)),
		model.WithCondition(condition),
		model.WithConditionOr(conditionOr),
	}
	if in.EmploymentType != "" || in.EmploymentSignupStatus != "" {
		options = append(options, model.WithLeftJoin(dao.DriverEmploymentSignup.Table(), model.OnAnd(
			model.OnEqual(
				model.Field(dao.DriverEmploymentSignup.Table(), dao.DriverEmploymentSignup.DriverId),
				model.Field(dao.DriverRegion.Table(), dao.DriverRegion.DriverId),
			),
			model.OnEqual(
				model.Field(dao.DriverEmploymentSignup.Table(), dao.DriverEmploymentSignup.RegionId),
				model.Field(dao.DriverRegion.Table(), dao.DriverRegion.RegionId),
			),
		)))
	}

	list := make([]*dto.DriverItemByAdmin, 0, in.PageSize)

	totalCount, err := model.Count[po.Driver](ctx, dao.Driver, options...)
	if err != nil {
		return
	}
	if totalCount > 0 {
		subModel, modErr := model.FindModel[po.Driver](ctx, dao.Driver, append(options,
			model.WithFields(
				model.Field(dao.Driver.Table(), dao.Driver.Id, "pk"),
				model.Field(dao.DriverRegion.Table(), dao.DriverRegion.RegionId),
			),
			model.WithScope(func(mod *gdb.Model) *gdb.Model {
				return mod.OrderDesc(model.Field(dao.Driver.Table(), dao.Driver.CreatedAt)).OrderDesc(model.Field(dao.Driver.Table(), dao.Driver.Id)).OrderAsc(model.Field(dao.DriverRegion.Table(), dao.DriverRegion.Id)).Page(in.PageNo, in.PageSize)
			}),
		)...)
		if modErr != nil {
			err = modErr
			return
		}

		listModel, modErr := model.FindModel[po.Driver](ctx, dao.Driver, model.WithFrom[po.Driver](dao.Driver, subModel, "sub"),
			model.WithInnerJoin(dao.Driver.Table(),
				model.OnEqual(
					model.Field(dao.Driver.Table(), dao.Driver.Id),
					model.Field("sub", "pk"),
				),
			),
			model.WithLeftJoin(dao.DriverAccount.Table(),
				model.OnEqual(
					model.Field(dao.DriverAccount.Table(), dao.DriverAccount.DriverId),
					model.Field(dao.Driver.Table(), dao.Driver.DriverId),
				),
			),
			model.WithLeftJoin(dao.DriverEmploymentSignup.Table(), model.OnAnd(
				model.OnEqual(
					model.Field(dao.DriverEmploymentSignup.Table(), dao.DriverEmploymentSignup.DriverId),
					model.Field(dao.Driver.Table(), dao.Driver.DriverId),
				),
				model.OnEqual(
					model.Field(dao.DriverEmploymentSignup.Table(), dao.DriverEmploymentSignup.RegionId),
					model.Field("sub", dao.DriverRegion.RegionId),
				),
			)),
			model.WithFields(
				model.Field("sub", dao.DriverRegion.RegionId),
				model.Field(dao.Driver.Table(), dao.Driver.DriverId),
				model.Field(dao.Driver.Table(), dao.Driver.PhoneNumber),
				model.Field(dao.Driver.Table(), dao.Driver.Name),
				model.Field(dao.Driver.Table(), dao.Driver.Gender),
				model.Field(dao.Driver.Table(), dao.Driver.Rate),
				model.Field(dao.Driver.Table(), dao.Driver.ServiceCount),
				model.Field(dao.Driver.Table(), dao.Driver.Status),
				model.Field(dao.Driver.Table(), dao.Driver.DisableReason),
				model.Field(dao.Driver.Table(), dao.Driver.CreatedAt),
				model.Field(dao.DriverAccount.Table(), dao.DriverAccount.Balance),
				model.Field(dao.DriverEmploymentSignup.Table(), dao.DriverEmploymentSignup.EmploymentType),
				model.Field(dao.DriverEmploymentSignup.Table(), dao.DriverEmploymentSignup.ExpiredAt),
			),
			model.WithScope(func(mod *gdb.Model) *gdb.Model {
				return mod.OrderDesc(model.Field(dao.Driver.Table(), dao.Driver.CreatedAt)).OrderDesc(model.Field(dao.Driver.Table(), dao.Driver.Id))
			}),
		)
		if modErr != nil {
			err = modErr
			return
		}
		if err = listModel.Scan(&list); err != nil {
			return
		}

		for _, item := range list {
			if item.RegionID != "" {
				regionInfoOut, svcErr := service.Region().InfoOrNil(ctx, &dto.RegionInfoIn{
					RegionID: item.RegionID,
				})
				if svcErr != nil {
					err = svcErr
					return
				}
				if regionInfoOut != nil {
					item.RegionName = regionInfoOut.RegionName
				}
			}
			if !item.ExpiredAt.IsZero() {
				if item.ExpiredAt.After(now) {
					item.EmploymentSignupStatus = constant.DriverEmploymentSignupStatusSigned
				} else {
					item.EmploymentSignupStatus = constant.DriverEmploymentSignupStatusExpired
				}
			} else {
				item.EmploymentSignupStatus = constant.DriverEmploymentSignupStatusUnsigned
			}
		}
	}

	return &dto.DriverListByAdminOut{
		List:       list,
		TotalCount: totalCount,
	}, nil
}
