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
	ruleDetails := make([]*dto.BillingRuleItem, 0)
	if value, ok := in.RuleDetails.([]*dto.BillingRuleItem); ok {
		ruleDetails = value
	} else {
		if err = gconv.Scan(in.RuleDetails, &ruleDetails); err != nil {
			return
		}
	}

	ruleItem := (*dto.BillingRuleItem)(nil)
	for _, ruleItem = range ruleDetails {
		startTime := ruleItem.StartTime
		endTime := ruleItem.EndTime
		if (startTime < endTime && in.Time >= startTime && in.Time <= endTime) || (startTime > endTime && (in.Time >= startTime || in.Time <= endTime)) {
			break
		} else {
			ruleItem = nil
		}
	}
	if ruleItem == nil {
		err = errcode.New(errcode.ErrValidationFailed, "当前时段未设置计费规则")
		return
	}

	return &dto.BillingRuleItemOut{
		RuleItem: ruleItem,
	}, nil
}
