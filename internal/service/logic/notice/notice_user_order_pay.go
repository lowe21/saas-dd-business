package notice

import (
	"context"
	"uuid"

	"github.com/lowe21/lxv/pkg/socket"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/service/dto"
)

// UserOrderPay 通知用户支付订单
//
// 参数:
//   - ctx: 上下文
//   - in.UserID: 用户编号
//   - in.OrderID: 订单编号
//
// 返回:
//   - out: 无
//   - err: 错误
func (n *Notice) UserOrderPay(ctx context.Context, in *dto.NoticeUserOrderPayIn) (out *dto.NoticeUserOrderPayOut, err error) {
	if err = socket.Notice(ctx, socket.Message(
		uuid.NewV7().String(),
		"orderPay",
		in,
	), []string{in.UserID}, constant.IdentityTypeUser); err != nil {
		return
	}

	return &dto.NoticeUserOrderPayOut{}, nil
}
