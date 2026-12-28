package order

import (
	"context"

	"github.com/lowe21/lxv/pkg/errcode"

	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// ModeDetails 订单模式详情
//
// 参数:
//   - ctx: 上下文
//   - in.ModeID: 模式编号
//   - in.RegionID: 区域编号
//   - in.Time: 时间
//
// 返回:
//   - out.RuleItem: 规则项
//   - out.RuleDetails: 规则明细
//   - out.DirectionPolicy: 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
//   - out.DispatchPolicy: 派单策略；SYSTEM=系统派单，MIXED=混合派单，GRAB=抢单
//   - err: 错误
func (o *Order) ModeDetails(ctx context.Context, in *dto.OrderModeDetailsIn) (out *dto.OrderModeDetailsOut, err error) {
	orderModeInfoOut, err := service.Order().ModeInfoOrNil(ctx, &dto.OrderModeInfoIn{
		ModeID: in.ModeID,
	})
	if err != nil {
		return
	}
	if orderModeInfoOut == nil || !orderModeInfoOut.Status {
		err = errcode.New(errcode.ErrNotFound, "当前区域未配置订单模式")
		return
	}
	if orderModeInfoOut.RegionID != in.RegionID {
		err = errcode.New(errcode.ErrNotFound, "当前区域与订单模式不匹配")
		return
	}

	orderModeRuleItemOut, err := service.Order().ModeRuleItem(ctx, &dto.OrderModeRuleItemIn{
		RuleDetails: orderModeInfoOut.RuleDetails,
		Time:        in.Time,
	})
	if err != nil {
		return
	}

	return &dto.OrderModeDetailsOut{
		RuleItem:        orderModeRuleItemOut.RuleItem,
		RuleDetails:     orderModeInfoOut.RuleDetails,
		DirectionPolicy: orderModeInfoOut.DirectionPolicy,
		DispatchPolicy:  orderModeInfoOut.DispatchPolicy,
	}, nil
}
