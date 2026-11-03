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
