package notice

import (
	"context"
	"uuid"

	"github.com/lowe21/lxv/pkg/socket"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/service/dto"
)

// DriverOrderCancelled 通知司机订单已取消
//
// 参数:
//   - ctx: 上下文
//   - in.DriverID: 司机编号
//   - in.OrderID: 订单编号
//   - in.CancelType: 取消类型；USER=用户取消，ADMIN=后台取消
//   - in.CancelReason: 取消原因
//
// 返回:
//   - out: 无
//   - err: 错误
func (n *Notice) DriverOrderCancelled(ctx context.Context, in *dto.NoticeDriverOrderCancelledIn) (out *dto.NoticeDriverOrderCancelledOut, err error) {
	if err = socket.Notice(ctx, socket.Message(
		uuid.NewV7().String(),
		"orderCancelled",
		in,
	), []string{in.DriverID}, constant.IdentityTypeDriver); err != nil {
		return
	}

	return &dto.NoticeDriverOrderCancelledOut{}, nil
}
