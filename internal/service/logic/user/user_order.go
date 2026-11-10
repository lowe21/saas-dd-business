package user

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service/dto"
)

// Order 用户订单
//
// 参数:
//   - ctx: 上下文
//   - in.UserID: 用户编号
//
// 返回:
//   - out.OrderID: 订单编号
//   - err: 错误
func (u *User) Order(ctx context.Context, in *dto.UserOrderIn) (out *dto.UserOrderOut, err error) {
	userOrderEntity, err := model.FindOne[po.UserOrder](ctx, dao.UserOrder, model.WithUK(gdb.Map{
		dao.UserOrder.UserId: in.UserID,
	}))
	if err != nil {
		return
	}

	orderID := ""
	if userOrderEntity != nil {
		orderID = userOrderEntity.OrderId
	}

	return &dto.UserOrderOut{
		OrderID: orderID,
	}, nil
}
