package notice

import (
	"context"
	"uuid"

	"github.com/lowe21/lxv/pkg/socket"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/service/dto"
)

// DriverOrderAccept 通知司机接单
//
// 参数:
//   - ctx: 上下文
//   - in.DriverID: 司机编号
//   - in.OrderID: 订单编号
//   - in.OriginAddress: 出发地
//   - in.DestinationAddress: 目的地
//
// 返回:
//   - out: 无
//   - err: 错误
func (n *Notice) DriverOrderAccept(ctx context.Context, in *dto.NoticeDriverOrderAcceptIn) (out *dto.NoticeDriverOrderAcceptOut, err error) {
	if err = socket.Notice(ctx, socket.Message(
		uuid.NewV7().String(),
		"driverOrderAccept",
		in,
	), []string{in.DriverID}, constant.IdentityTypeDriver); err != nil {
		return
	}

	return &dto.NoticeDriverOrderAcceptOut{}, nil
}
