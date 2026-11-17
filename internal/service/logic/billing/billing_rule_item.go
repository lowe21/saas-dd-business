package billing

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"

	"github.com/lowe21/lxv/pkg/errcode"

	"saas-dd-business/internal/service/dto"
)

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
func (b *Billing) RuleItem(_ context.Context, in *dto.BillingRuleItemIn) (out *dto.BillingRuleItemOut, err error) {
	ruleDetails, ok := in.RuleDetails.([]*dto.BillingRuleItem)
	if !ok {
		if err = gconv.Scan(in.RuleDetails, &ruleDetails); err != nil {
			return
		}
	}

	for _, ruleItem := range ruleDetails {
		if (ruleItem.StartTime < ruleItem.EndTime && in.Time >= ruleItem.StartTime && in.Time <= ruleItem.EndTime) || (ruleItem.StartTime > ruleItem.EndTime && (in.Time >= ruleItem.StartTime || in.Time <= ruleItem.EndTime)) {
			out = &dto.BillingRuleItemOut{
				RuleItem: ruleItem,
			}
			return
		}
	}

	return nil, errcode.New(errcode.ErrValidationFailed, "当前时段未设置计费规则")
}
