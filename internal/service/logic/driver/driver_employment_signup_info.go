package driver

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/gtime"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service/dto"
)

// EmploymentSignupInfo 司机用工签约信息
//
// 参数:
//   - ctx: 上下文
//   - in.DriverID: 司机编号
//   - in.RegionID: 区域编号
//
// 返回:
//   - out.EmploymentID: 用工编号
//   - out.EmploymentType: 用工类型；FULL_TIME=全职，PART_TIME=兼职
//   - out.MonthlyFee: 包月费用；单位：元/月
//   - out.CommissionRatio: 抽成比例；单位：百分比/单
//   - out.CommissionFee: 抽成费用；单位：元/单
//   - out.ExpiredAt: 到期时间
//   - out.Version: 版本
//   - err: 错误
func (d *Driver) EmploymentSignupInfo(ctx context.Context, in *dto.DriverEmploymentSignupInfoIn) (out *dto.DriverEmploymentSignupInfoOut, err error) {
	defer func() {
		if err == nil && out == nil {
			out = &dto.DriverEmploymentSignupInfoOut{
				ExpiredAt: gtime.New(),
			}
		}
	}()

	entity, err := model.FindOne[po.DriverEmploymentSignup](ctx, dao.DriverEmploymentSignup, model.WithUK(gdb.Map{
		dao.DriverEmploymentSignup.DriverId: in.DriverID,
		dao.DriverEmploymentSignup.RegionId: in.RegionID,
	}))
	if err != nil || entity == nil {
		return
	}

	return &dto.DriverEmploymentSignupInfoOut{
		EmploymentID:    entity.EmploymentId,
		EmploymentType:  entity.EmploymentType,
		MonthlyFee:      entity.MonthlyFee,
		CommissionRatio: entity.CommissionRatio,
		CommissionFee:   entity.CommissionFee,
		ExpiredAt:       entity.ExpiredAt,
		Version:         entity.Version,
	}, nil
}
