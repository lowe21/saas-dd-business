package order

import (
	"context"

	"github.com/lowe21/lxv/pkg/errcode"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/service/dto"
)

// CheckCancelByUser 用户取消订单检查
//
// 参数:
//   - ctx: 上下文
//   - in.Status: 状态；CREATED=已下单，DISPATCHING=派单中，ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=到达出发地，WAITING=等候中，DRIVING=行驶中，WAITING_MIDWAY=中途等候，ARRIVED_DESTINATION=到达目的地，UNPAID=未支付，PAID=已支付，CANCELLED=已取消
//
// 返回:
//   - out: 无
//   - err: 错误
func (o *Order) CheckCancelByUser(_ context.Context, in *dto.OrderCheckCancelByUserIn) (out *dto.OrderCheckCancelByUserOut, err error) {
	switch in.Status {
	case constant.OrderStatusCreated, constant.OrderStatusDispatching, constant.OrderStatusAccepted, constant.OrderStatusGoingOrigin, constant.OrderStatusArrivedOrigin, constant.OrderStatusWaiting:
	case constant.OrderStatusDriving, constant.OrderStatusWaitingMidway, constant.OrderStatusArrivedDestination, constant.OrderStatusUnpaid:
		err = errcode.New(errcode.ErrValidationFailed, "订单进行中不能取消")
		return
	case constant.OrderStatusPaid:
		err = errcode.New(errcode.ErrValidationFailed, "订单已完成")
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
