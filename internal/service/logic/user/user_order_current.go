package user

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service/dto"
)

// OrderCurrent 用户当前订单
//
// 参数:
//   - ctx: 上下文
//   - in.UserID: 用户编号
//
// 返回:
//   - out.OrderID: 订单编号
//   - err: 错误
func (u *User) OrderCurrent(ctx context.Context, in *dto.UserOrderCurrentIn) (out *dto.UserOrderCurrentOut, err error) {
	entity, err := model.FindOne[po.UserOrderCurrent](ctx, dao.UserOrderCurrent, model.WithUK(gdb.Map{
		dao.UserOrderCurrent.UserId: in.UserID,
	}))
	if err != nil {
		return
	}

	orderID := ""
	if entity != nil {
		orderID = entity.OrderId
	}

	return &dto.UserOrderCurrentOut{
		OrderID: orderID,
	}, nil
}
