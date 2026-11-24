package order

import (
	"context"

	"github.com/lowe21/lxv/pkg/errcode"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/service/dto"
)

// CheckCancelByUser 用户检查取消订单
//
// 参数:
//   - ctx: 上下文
//   - in.Status: 状态；CREATED=已下单，DISPATCHING=派单中，ACCEPTED=已接单，READIED=已就位，WAITING=等候中，DRIVING=行驶中，WAITING_MIDWAY=中途等候，ARRIVED=已到达，UNPAID=未支付，PAID=已支付，CANCELLED=已取消
//
// 返回:
//   - out: 无
//   - err: 错误
func (o *Order) CheckCancelByUser(_ context.Context, in *dto.OrderCheckCancelByUserIn) (out *dto.OrderCheckCancelByUserOut, err error) {
	switch in.Status {
	case constant.OrderStatusCreated, constant.OrderStatusDispatching, constant.OrderStatusAccepted, constant.OrderStatusReadied, constant.OrderStatusWaiting:
	case constant.OrderStatusDriving, constant.OrderStatusWaitingMidway, constant.OrderStatusArrived:
		err = errcode.New(errcode.ErrValidationFailed, "订单进行中不能取消")
		return
	case constant.OrderStatusCancelled:
		err = errcode.New(errcode.ErrValidationFailed, "订单已取消")
		return
	default:
		err = errcode.New(errcode.ErrValidationFailed, "订单状态无效")
		return
	}

	return &dto.OrderCheckCancelByUserOut{}, nil
}
