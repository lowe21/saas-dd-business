package notice

import (
	"context"
	"uuid"

	"github.com/lowe21/lxv/pkg/socket"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/service/dto"
)

// UserOrderCancelled 通知用户订单已取消
//
// 参数:
//   - ctx: 上下文
//   - in.UserID: 用户编号
//   - in.OrderID: 订单编号
//   - in.CancelType: 取消类型；DRIVER=司机取消，ADMIN=后台取消，SYSTEM=系统取消
//   - in.CancelReason: 取消原因
//
// 返回:
//   - out: 无
//   - err: 错误
func (n *Notice) UserOrderCancelled(ctx context.Context, in *dto.NoticeUserOrderCancelledIn) (out *dto.NoticeUserOrderCancelledOut, err error) {
	if err = socket.Notice(ctx, socket.Message(
		uuid.NewV7().String(),
		"orderCancelled",
		in,
	), []string{in.UserID}, constant.IdentityTypeUser); err != nil {
		return
	}

	return &dto.NoticeUserOrderCancelledOut{}, nil
}
