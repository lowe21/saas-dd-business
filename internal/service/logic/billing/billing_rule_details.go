package billing

import (
	"context"

	"github.com/lowe21/lxv/pkg/errcode"

	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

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
func (b *Billing) RuleDetails(ctx context.Context, in *dto.BillingRuleDetailsIn) (out *dto.BillingRuleDetailsOut, err error) {
	billingRuleInfoOut, err := service.Billing().RuleInfoOrNil(ctx, &dto.BillingRuleInfoIn{
		RuleID: in.RuleID,
	})
	if err != nil {
		return
	}
	if billingRuleInfoOut == nil || !billingRuleInfoOut.Status {
		err = errcode.New(errcode.ErrValidationFailed, "当前区域未设置计费规则")
		return
	}

	billingRuleItemOut, err := service.Billing().RuleItem(ctx, &dto.BillingRuleItemIn{
		RuleDetails: billingRuleInfoOut.RuleDetails,
		Time:        in.Time,
	})
	if err != nil {
		return
	}

	return &dto.BillingRuleDetailsOut{
		RuleItem:        billingRuleItemOut.RuleItem,
		RuleDetails:     billingRuleInfoOut.RuleDetails,
		DirectionPolicy: billingRuleInfoOut.DirectionPolicy,
	}, nil
}
