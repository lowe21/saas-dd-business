package admin

import (
	"context"

	"github.com/tidwall/geojson"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/os/gtime"

	"github.com/lowe21/lxv/pkg/errcode"
	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service/dto"
)

// CheckConfig 检查配置
//
// 参数:
//   - ctx: 上下文
//   - in.RegionID: 区域编号
//   - in.Region: 区域
//   - in.OrderMode: 订单模式
//   - in.DriverEmploymentList: 司机用工列表
//
// 返回:
//   - out: 无
//   - err: 错误
func (a *Admin) CheckConfig(ctx context.Context, in *dto.AdminCheckConfigIn) (out *dto.AdminCheckConfigOut, err error) {
	geoJSON, err := gjson.EncodeString(in.Region.RegionFence)
	if err != nil {
		err = errcode.New(errcode.ErrValidationFailed, "区域围栏GeoJSON格式错误")
		return
	}

	if _, err = geojson.Parse(geoJSON, &geojson.ParseOptions{
		RequireValid:      true,
		DisableCircleType: true,
	}); err != nil {
		err = errcode.New(errcode.ErrValidationFailed, "区域围栏GeoJSON解析失败")
		return
	}

	ruleCoverage := [24 * 60]bool{}
	for _, ruleItem := range in.OrderMode.RuleDetails {
		startTime := gtime.NewFromStrFormat(ruleItem.StartTime, "H:i")
		if startTime == nil || startTime.Format("H:i") != ruleItem.StartTime {
			err = errcode.New(errcode.ErrValidationFailed, "订单模式规则开始时间格式错误")
			return
		}
		endTime := gtime.NewFromStrFormat(ruleItem.EndTime, "H:i")
		if endTime == nil || endTime.Format("H:i") != ruleItem.EndTime {
			err = errcode.New(errcode.ErrValidationFailed, "订单模式规则结束时间格式错误")
			return
		}

		startMinute := startTime.Hour()*60 + startTime.Minute()
		endMinute := endTime.Hour()*60 + endTime.Minute()
		if startMinute == endMinute {
			err = errcode.New(errcode.ErrValidationFailed, "订单模式规则开始和结束时间不能相同")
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
	for i := range ruleCoverage {
		if !ruleCoverage[i] {
			err = errcode.New(errcode.ErrValidationFailed, "订单模式规则时间段必须连续且覆盖全天")
			return
		}
	}

	employmentTypes := make(map[string]struct{}, len(in.DriverEmploymentList))
	for _, driverEmploymentItem := range in.DriverEmploymentList {
		if _, ok := employmentTypes[driverEmploymentItem.EmploymentType]; ok {
			err = errcode.New(errcode.ErrValidationFailed, "司机用工类型不能重复")
			return
		}
		employmentTypes[driverEmploymentItem.EmploymentType] = struct{}{}
	}

	condition := gdb.Map{}
	if in.RegionID != "" {
		condition[model.WhereNotEqual(dao.Region.RegionId)] = in.RegionID
	} else {
		count, modErr := model.Count[po.Region](ctx, dao.Region)
		if modErr != nil {
			err = modErr
			return
		}
		if count >= constant.RegionMaxCount {
			err = errcode.New(errcode.ErrValidationFailed, "区域数量已达上限")
			return
		}
	}

	exist, err := model.Exist[po.Region](ctx, dao.Region, model.WithCondition(condition), model.WithConditionOr(gdb.Map{
		dao.Region.RegionCode: in.Region.RegionCode,
		dao.Region.RegionName: in.Region.RegionName,
	}))
	if err != nil {
		return
	}
	if exist {
		err = errcode.New(errcode.ErrValidationFailed, "区域编码或名称已存在")
		return
	}

	return &dto.AdminCheckConfigOut{}, nil
}
