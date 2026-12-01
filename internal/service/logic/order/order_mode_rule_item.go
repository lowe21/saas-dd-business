package order

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"

	"github.com/lowe21/lxv/pkg/errcode"

	"saas-dd-business/internal/service/dto"
)

// ModeRuleItem 订单模式规则项
//
// 参数:
//   - ctx: 上下文
//   - in.RuleDetails: 规则明细
//   - in.Time: 时间
//
// 返回:
//   - out.RuleItem: 规则项
//   - err: 错误
func (o *Order) ModeRuleItem(_ context.Context, in *dto.OrderModeRuleItemIn) (out *dto.OrderModeRuleItemOut, err error) {
	ruleDetails, ok := in.RuleDetails.([]*dto.OrderModeRuleItem)
	if !ok {
		if err = gconv.Scan(in.RuleDetails, &ruleDetails); err != nil {
			return
		}
	}

	for _, ruleItem := range ruleDetails {
		if (ruleItem.StartTime < ruleItem.EndTime && in.Time >= ruleItem.StartTime && in.Time <= ruleItem.EndTime) || (ruleItem.StartTime > ruleItem.EndTime && (in.Time >= ruleItem.StartTime || in.Time <= ruleItem.EndTime)) {
			out = &dto.OrderModeRuleItemOut{
				RuleItem: ruleItem,
			}
			break
		}
	}

	if out == nil {
		err = errcode.New(errcode.ErrValidationFailed, "当前时段未设置计费规则")
	}

	return
}
