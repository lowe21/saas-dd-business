package admin

import (
	"context"

	"github.com/gogf/gf/v2/os/gtime"

	"github.com/lowe21/lxv/pkg/errcode"

	"saas-dd-business/internal/service/dto"
)

// CheckConfig 检查配置
//
// 参数:
//   - ctx: 上下文
//   - in.OrderMode: 订单模式
//   - in.DriverEmployments: 司机用工
//
// 返回:
//   - out: 无
//   - err: 错误
func (a *Admin) CheckConfig(_ context.Context, in *dto.AdminCheckConfigIn) (out *dto.AdminCheckConfigOut, err error) {
	ruleCoverage := [24 * 60]bool{}
	for _, ruleItem := range in.OrderMode.RuleDetails {
		startTime := gtime.NewFromStrFormat(ruleItem.StartTime, "H:i")
		if startTime == nil {
			err = errcode.New(errcode.ErrValidationFailed, "订单模式规则开始时间格式错误")
			return
		}
		endTime := gtime.NewFromStrFormat(ruleItem.EndTime, "H:i")
		if endTime == nil {
			err = errcode.New(errcode.ErrValidationFailed, "订单模式规则结束时间格式错误")
			return
		}
		startMinute := startTime.Hour()*60 + startTime.Minute()
		endMinute := endTime.Hour()*60 + endTime.Minute()
		if startMinute == endMinute {
			err = errcode.New(errcode.ErrValidationFailed, "订单模式规则开始时间和结束时间不能相同")
			return
		}
		for minute := startMinute; ; minute = (minute + 1) % len(ruleCoverage) {
			if ruleCoverage[minute] {
				err = errcode.New(errcode.ErrValidationFailed, "订单模式规则时间段不能重叠")
				return
			}
			ruleCoverage[minute] = true
			if minute == endMinute {
				break
			}
		}
	}
	for _, ok := range ruleCoverage {
		if !ok {
			err = errcode.New(errcode.ErrValidationFailed, "订单模式规则时间段必须连续且覆盖全天")
			return
		}
	}

	employmentTypes := make(map[string]bool, len(in.DriverEmployments))
	for _, driverEmployment := range in.DriverEmployments {
		if _, ok := employmentTypes[driverEmployment.EmploymentType]; ok {
			err = errcode.New(errcode.ErrValidationFailed, "司机用工类型不能重复")
			return
		}
		employmentTypes[driverEmployment.EmploymentType] = true
	}

	return &dto.AdminCheckConfigOut{}, nil
}
