// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	"saas-dd-business/internal/service/dto"
)

type (
	IBilling interface {
		// Estimate 计费预估
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.OriginAddress: 出发地
		//   - in.OriginLongitude: 出发地经度
		//   - in.OriginLatitude: 出发地纬度
		//   - in.DestinationAddress: 目的地
		//   - in.DestinationLongitude: 目的地经度
		//   - in.DestinationLatitude: 目的地纬度
		//
		// 返回:
		//   - out.EstimateMileage: 预估里程；单位：公里
		//   - out.EstimateDuration: 预估时长；单位：分钟
		//   - out.EstimateDetails: 预估明细
		//   - out.EstimateAmount: 预估金额
		//   - err: 错误
		Estimate(ctx context.Context, in *dto.BillingEstimateIn) (out *dto.BillingEstimateOut, err error)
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
		RuleDetail(ctx context.Context, in *dto.BillingRuleDetailIn) (out *dto.BillingRuleDetailOut, err error)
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
		RuleDetailOrNil(ctx context.Context, in *dto.BillingRuleDetailIn) (out *dto.BillingRuleDetailOut, err error)
		// RuleInfo 计费规则信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.BillingRuleID: 计费规则编号
		//
		// 返回:
		//   - out.RegionID: 区域编号
		//   - out.BillingRuleName: 计费规则名称
		//   - out.BillingRuleDetails: 计费规则
		//   - out.DirectionPolicy: 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
		//   - out.IsDefault: 是否默认
		//   - out.Status: 状态；true=启用，false=禁用
		//   - out.Version: 乐观锁版本号
		//   - err: 错误
		RuleInfo(ctx context.Context, in *dto.BillingRuleInfoIn) (out *dto.BillingRuleInfoOut, err error)
		// RuleInfoOrNil 计费规则信息，可以返回nil
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.BillingRuleID: 计费规则编号
		//
		// 返回:
		//   - out.RegionID: 区域编号
		//   - out.BillingRuleName: 计费规则名称
		//   - out.BillingRuleDetails: 计费规则
		//   - out.DirectionPolicy: 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
		//   - out.IsDefault: 是否默认
		//   - out.Status: 状态；true=启用，false=禁用
		//   - out.Version: 乐观锁版本号
		//   - err: 错误
		RuleInfoOrNil(ctx context.Context, in *dto.BillingRuleInfoIn) (out *dto.BillingRuleInfoOut, err error)
	}
)

var (
	localBilling IBilling
)

func Billing() IBilling {
	if localBilling == nil {
		panic("implement not found for interface IBilling, forgot register?")
	}
	return localBilling
}

func RegisterBilling(i IBilling) {
	localBilling = i
}
