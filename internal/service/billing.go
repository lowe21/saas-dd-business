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
		//   - out.EstimateID: 预估编号
		//   - out.EstimateMileage: 预估里程；单位：公里
		//   - out.EstimateDuration: 预估时长；单位：分钟
		//   - out.EstimateDetails: 预估明细
		//   - out.EstimateAmount: 预估金额；单位：元
		//   - err: 错误
		Estimate(ctx context.Context, in *dto.BillingEstimateIn) (out *dto.BillingEstimateOut, err error)
		// EstimateInfo 计费预估信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.EstimateID: 预估编号
		//
		// 返回:
		//   - out.RegionID: 区域编号
		//   - out.OriginAddress: 出发地
		//   - out.OriginLongitude: 出发地经度
		//   - out.OriginLatitude: 出发地纬度
		//   - out.DestinationAddress: 目的地
		//   - out.DestinationLongitude: 目的地经度
		//   - out.DestinationLatitude: 目的地纬度
		//   - out.BillingRuleID: 计费规则编号
		//   - out.BillingRuleDetails: 计费规则明细
		//   - out.DirectionPolicy: 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
		//   - out.EstimateMileage: 预估里程；单位：公里
		//   - out.EstimateDuration: 预估时长；单位：分钟
		//   - out.EstimateDetails: 预估明细
		//   - out.EstimateAmount: 预估金额；单位：元
		//   - out.CreatedAt: 创建时间
		//   - out.UpdatedAt: 更新时间
		//   - out.Version: 乐观锁版本号
		//   - err: 错误
		EstimateInfo(ctx context.Context, in *dto.BillingEstimateInfoIn) (out *dto.BillingEstimateInfoOut, err error)
		// EstimateInfoOrNil 计费预估信息，不存在则返回nil
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.EstimateID: 预估编号
		//
		// 返回:
		//   - out.RegionID: 区域编号
		//   - out.OriginAddress: 出发地
		//   - out.OriginLongitude: 出发地经度
		//   - out.OriginLatitude: 出发地纬度
		//   - out.DestinationAddress: 目的地
		//   - out.DestinationLongitude: 目的地经度
		//   - out.DestinationLatitude: 目的地纬度
		//   - out.BillingRuleID: 计费规则编号
		//   - out.BillingRuleDetails: 计费规则明细
		//   - out.DirectionPolicy: 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
		//   - out.EstimateMileage: 预估里程；单位：公里
		//   - out.EstimateDuration: 预估时长；单位：分钟
		//   - out.EstimateDetails: 预估明细
		//   - out.EstimateAmount: 预估金额；单位：元
		//   - out.CreatedAt: 创建时间
		//   - out.UpdatedAt: 更新时间
		//   - out.Version: 乐观锁版本号
		//   - err: 错误
		EstimateInfoOrNil(ctx context.Context, in *dto.BillingEstimateInfoIn) (out *dto.BillingEstimateInfoOut, err error)
		// RuleDetails 计费规则明细
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.RuleID: 规则编号
		//   - in.Time: 时间
		//
		// 返回:
		//   - out.RuleItem: 规则项
		//   - out.RuleDetails: 规则明细
		//   - out.DirectionPolicy: 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
		//   - err: 错误
		RuleDetails(ctx context.Context, in *dto.BillingRuleDetailsIn) (out *dto.BillingRuleDetailsOut, err error)
		// RuleInfo 计费规则信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.RuleID: 规则编号
		//
		// 返回:
		//   - out.RegionID: 区域编号
		//   - out.RuleName: 规则名称
		//   - out.RuleDetails: 规则明细
		//   - out.DirectionPolicy: 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
		//   - out.IsDefault: 是否默认
		//   - out.Status: 状态；true=启用，false=禁用
		//   - out.CreatedAt: 创建时间
		//   - out.UpdatedAt: 更新时间
		//   - out.Version: 乐观锁版本号
		//   - err: 错误
		RuleInfo(ctx context.Context, in *dto.BillingRuleInfoIn) (out *dto.BillingRuleInfoOut, err error)
		// RuleInfoOrNil 计费规则信息，不存在则返回nil
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.RuleID: 规则编号
		//
		// 返回:
		//   - out.RegionID: 区域编号
		//   - out.RuleName: 规则名称
		//   - out.RuleDetails: 规则明细
		//   - out.DirectionPolicy: 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
		//   - out.IsDefault: 是否默认
		//   - out.Status: 状态；true=启用，false=禁用
		//   - out.CreatedAt: 创建时间
		//   - out.UpdatedAt: 更新时间
		//   - out.Version: 乐观锁版本号
		//   - err: 错误
		RuleInfoOrNil(ctx context.Context, in *dto.BillingRuleInfoIn) (out *dto.BillingRuleInfoOut, err error)
		// RuleItem 计费规则项
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.RuleDetails: 规则明细
		//   - in.Time: 时间
		//
		// 返回:
		//   - out.RuleItem: 规则项
		//   - err: 错误
		RuleItem(_ context.Context, in *dto.BillingRuleItemIn) (out *dto.BillingRuleItemOut, err error)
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
