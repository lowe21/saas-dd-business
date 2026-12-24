package driver

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/util/gconv"

	"github.com/lowe21/lxv/pkg/errcode"
	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// EmploymentInfo 司机用工信息
//
// 参数:
//   - ctx: 上下文
//   - in.EmploymentID: 用工编号
//
// 返回:
//   - out.RegionID: 区域编号
//   - out.EmploymentType: 用工类型；FULL_TIME=全职，PART_TIME=兼职
//   - out.MonthlyFee: 包月费用；单位：元/月
//   - out.CommissionRatio: 抽成比例；单位：百分比/单
//   - out.CommissionFee: 抽成费用；单位：元/单
//   - out.Status: 状态；true=启用，false=禁用
//   - out.Version: 版本
//   - err: 错误
func (d *Driver) EmploymentInfo(ctx context.Context, in *dto.DriverEmploymentInfoIn) (out *dto.DriverEmploymentInfoOut, err error) {
	out, err = service.Driver().EmploymentInfoOrNil(ctx, in)
	if err != nil {
		return
	}
	if out == nil {
		err = errcode.New(errcode.ErrNotFound, "司机用工不存在")
	}

	return
}

// EmploymentInfoOrNil 司机用工信息，不存在则返回nil
//
// 参数:
//   - ctx: 上下文
//   - in.EmploymentID: 用工编号
//
// 返回:
//   - out.RegionID: 区域编号
//   - out.EmploymentType: 用工类型；FULL_TIME=全职，PART_TIME=兼职
//   - out.MonthlyFee: 包月费用；单位：元/月
//   - out.CommissionRatio: 抽成比例；单位：百分比/单
//   - out.CommissionFee: 抽成费用；单位：元/单
//   - out.Status: 状态；true=启用，false=禁用
//   - out.Version: 版本
//   - err: 错误
func (d *Driver) EmploymentInfoOrNil(ctx context.Context, in *dto.DriverEmploymentInfoIn) (out *dto.DriverEmploymentInfoOut, err error) {
	entity, err := model.FindOne[po.DriverEmployment](ctx, dao.DriverEmployment, model.WithUK(gdb.Map{
		dao.DriverEmployment.EmploymentId: in.EmploymentID,
	}))
	if err != nil || entity == nil {
		return
	}

	return &dto.DriverEmploymentInfoOut{
		RegionID:        entity.RegionId,
		EmploymentType:  entity.EmploymentType,
		MonthlyFee:      entity.MonthlyFee,
		CommissionRatio: entity.CommissionRatio,
		CommissionFee:   entity.CommissionFee,
		Status:          gconv.Bool(entity.Status),
		Version:         entity.Version,
	}, nil
}
