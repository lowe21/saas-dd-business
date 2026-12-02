package notice

import (
	"context"
	"uuid"

	"github.com/lowe21/lxv/pkg/socket"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/service/dto"
)

// UserOrderBillingInfo 通知用户订单计费信息
//
// 参数:
//   - ctx: 上下文
//   - in.UserID: 用户编号
//   - in.OrderID: 订单编号
//   - in.DrivingMileage: 行驶里程；单位：公里
//   - in.DrivingDuration: 行驶时长；单位：分钟
//   - in.WaitingDuration: 等候时长；单位：分钟
//   - in.TotalAmount: 总金额；单位：元
//   - in.Version: 版本号
//
// 返回:
//   - out: 无
//   - err: 错误
func (n *Notice) UserOrderBillingInfo(ctx context.Context, in *dto.NoticeUserOrderBillingInfoIn) (out *dto.NoticeUserOrderBillingInfoOut, err error) {
	if err = socket.Notice(ctx, socket.Message(
		uuid.NewV7().String(),
		"orderBillingInfo",
		in,
	), []string{in.UserID}, constant.IdentityTypeUser); err != nil {
		return
	}

	return &dto.NoticeUserOrderBillingInfoOut{}, nil
}
