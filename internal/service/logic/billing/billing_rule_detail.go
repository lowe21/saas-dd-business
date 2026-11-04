package billing

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"

	"github.com/lowe21/lxv/pkg/errcode"

	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// RuleDetail 计费规则明细
//
// 参数:
//   - ctx: 上下文
//   - in.BillingRuleID: 计费规则编号
//   - in.BillingTime: 计费时间
//
// 返回:
//   - out.StartTime: 开始时间
//   - out.EndTime: 结束时间
//   - out.StartingPriceInsideRegion: 区域内起步价；单位：元
//   - out.StartingPriceInsideRegionIncludeMileage: 区域内起步价包含里程；单位：公里
//   - out.StartingPriceInsideRegionIncludeDuration: 区域内起步价包含时长；单位：分钟
//   - out.StartingPriceOutsideRegion: 区域外起步价；单位：元
//   - out.StartingPriceOutsideRegionIncludeMileage: 区域外起步价包含里程；单位：公里
//   - out.StartingPriceOutsideRegionIncludeDuration: 区域外起步价包含时长；单位：分钟
//   - out.MileagePrice: 里程费；单位：元/公里
//   - out.DurationPrice: 时长费；单位：元/分钟
//   - out.FreeWaitingDuration: 免费等候时长；单位：分钟
//   - out.WaitingPrice: 等候费；单位：元/分钟
//   - out.DirectionPolicy: 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
//   - err: 错误
func (b *Billing) RuleDetail(ctx context.Context, in *dto.BillingRuleDetailIn) (out *dto.BillingRuleDetailOut, err error) {
	billingRuleDetailOut, err := service.Billing().RuleDetail(ctx, in)
	if err != nil {
		return
	}
	if billingRuleDetailOut == nil {
		err = errcode.New(errcode.ErrValidationFailed, "计费规则明细不存在")
		return
	}

	return billingRuleDetailOut, nil

}

// RuleDetailOrNil 计费规则明细，可以返回nil
//
// 参数:
//   - ctx: 上下文
//   - in.BillingRuleID: 计费规则编号
//   - in.BillingTime: 计费时间
//
// 返回:
//   - out.StartTime: 开始时间
//   - out.EndTime: 结束时间
//   - out.StartingPriceInsideRegion: 区域内起步价；单位：元
//   - out.StartingPriceInsideRegionIncludeMileage: 区域内起步价包含里程；单位：公里
//   - out.StartingPriceInsideRegionIncludeDuration: 区域内起步价包含时长；单位：分钟
//   - out.StartingPriceOutsideRegion: 区域外起步价；单位：元
//   - out.StartingPriceOutsideRegionIncludeMileage: 区域外起步价包含里程；单位：公里
//   - out.StartingPriceOutsideRegionIncludeDuration: 区域外起步价包含时长；单位：分钟
//   - out.MileagePrice: 里程费；单位：元/公里
//   - out.DurationPrice: 时长费；单位：元/分钟
//   - out.FreeWaitingDuration: 免费等候时长；单位：分钟
//   - out.WaitingPrice: 等候费；单位：元/分钟
//   - out.DirectionPolicy: 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
//   - err: 错误
func (b *Billing) RuleDetailOrNil(ctx context.Context, in *dto.BillingRuleDetailIn) (out *dto.BillingRuleDetailOut, err error) {
	billingRuleInfoOut, err := service.Billing().RuleInfoOrNil(ctx, &dto.BillingRuleInfoIn{
		BillingRuleID: in.BillingRuleID,
	})
	if err != nil {
		return
	}
	if billingRuleInfoOut == nil || !billingRuleInfoOut.Status {
		return
	}

	for _, billingRuleDetail := range billingRuleInfoOut.BillingRuleDetails {
		startTime := billingRuleDetail.StartTime
		endTime := billingRuleDetail.EndTime
		if (startTime < endTime && in.BillingTime >= startTime && in.BillingTime <= endTime) || (startTime > endTime && (in.BillingTime >= startTime || in.BillingTime <= endTime)) {
			if err = gconv.Scan(billingRuleDetail, &out); err != nil {
				return
			}
			out.DirectionPolicy = billingRuleInfoOut.DirectionPolicy
			break
		}
	}

	return
}
