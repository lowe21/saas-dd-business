package user

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service/dto"
)

// OrderFriend 用户帮朋友叫
//
// 参数:
//   - ctx: 上下文
//   - in.UserID: 用户编号
//   - in.Date: 日期
//
// 返回:
//   - out.OrderCount: 剩余下单次数
//   - err: 错误
func (u *User) OrderFriend(ctx context.Context, in *dto.UserOrderFriendIn) (out *dto.UserOrderFriendOut, err error) {
	userOrderFriendEntity, err := model.FindOne[po.UserOrderFriend](ctx, dao.UserOrderFriend, model.WithUK(gdb.Map{
		dao.UserOrderFriend.UserId: in.UserID,
		dao.UserOrderFriend.Date:   in.Date,
	}))
	if err != nil {
		return
	}

	orderCount := constant.UserDailyFriendOrderCreateLimit
	if userOrderFriendEntity != nil {
		orderCount -= userOrderFriendEntity.OrderCount
		if orderCount < 0 {
			orderCount = 0
		}
	}

	return &dto.UserOrderFriendOut{
		OrderCount: orderCount,
	}, nil
}
