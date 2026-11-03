package billing

import (
	"context"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/util/gconv"

	"github.com/lowe21/lxv/pkg/errcode"
	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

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
func (b *Billing) RuleInfo(ctx context.Context, in *dto.BillingRuleInfoIn) (out *dto.BillingRuleInfoOut, err error) {
	billingRuleInfoOut, err := service.Billing().RuleInfoOrNil(ctx, in)
	if err != nil {
		return
	}
	if billingRuleInfoOut == nil {
		err = errcode.New(errcode.ErrValidationFailed, "计费规则不存在")
		return
	}

	return billingRuleInfoOut, nil
}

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
func (b *Billing) RuleInfoOrNil(ctx context.Context, in *dto.BillingRuleInfoIn) (out *dto.BillingRuleInfoOut, err error) {
	billingRuleEntity, err := model.FindOne[po.BillingRule](ctx, dao.BillingRule, model.WithUK(
		dao.BillingRule.BillingRuleId, in.BillingRuleID,
	))
	if err != nil || billingRuleEntity == nil {
		return
	}

	billingRuleDetails := make([]*dto.BillingRuleDetail, 0)
	if billingRuleEntity.BillingRuleDetails != "" {
		if err = gjson.Unmarshal([]byte(billingRuleEntity.BillingRuleDetails), &billingRuleDetails); err != nil {
			return
		}
	}

	return &dto.BillingRuleInfoOut{
		RegionID:           billingRuleEntity.RegionId,
		BillingRuleName:    billingRuleEntity.BillingRuleName,
		BillingRuleDetails: billingRuleDetails,
		DirectionPolicy:    billingRuleEntity.DirectionPolicy,
		IsDefault:          gconv.Bool(billingRuleEntity.IsDefault),
		Status:             gconv.Bool(billingRuleEntity.Status),
		Version:            billingRuleEntity.Version,
	}, nil
}
