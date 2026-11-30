package notice

import (
	"context"
	"uuid"

	"github.com/lowe21/lxv/pkg/socket"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/service/dto"
)

// DriverOrderStatusChanged 通知司机订单状态已变更
//
// 参数:
//   - ctx: 上下文
//   - in.DriverID: 司机编号
//   - in.OrderID: 订单编号
//   - in.Status: 状态；ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=已到达出发地，WAITING=等候中，DRIVING=行驶中，WAITING_MIDWAY=中途等候，ARRIVED_DESTINATION=已到达目的地，UNPAID=未支付，CANCELLED=已取消
//   - in.CancelType: 取消类型；USER=用户取消，ADMIN=后台取消
//   - in.CancelReason: 取消原因
//
// 返回:
//   - out: 无
//   - err: 错误
func (n *Notice) DriverOrderStatusChanged(ctx context.Context, in *dto.NoticeDriverOrderStatusChangedIn) (out *dto.NoticeDriverOrderStatusChangedOut, err error) {
	if err = socket.Notice(ctx, socket.Message(
		uuid.NewV7().String(),
		"orderStatusChanged",
		in,
	), []string{in.DriverID}, constant.IdentityTypeDriver); err != nil {
		return
	}

	return &dto.NoticeDriverOrderStatusChangedOut{}, nil
}
