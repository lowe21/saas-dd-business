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

// OrderCancel 用户取消订单
//
// 参数:
//   - ctx: 上下文
//   - in.UserID: 用户编号
//   - in.Date: 日期
//
// 返回:
//   - out.CancelCount: 剩余取消次数
//   - err: 错误
func (u *User) OrderCancel(ctx context.Context, in *dto.UserOrderCancelIn) (out *dto.UserOrderCancelOut, err error) {
	userOrderCancelEntity, err := model.FindOne[po.UserOrderCancel](ctx, dao.UserOrderCancel, model.WithUK(gdb.Map{
		dao.UserOrderCancel.UserId: in.UserID,
		dao.UserOrderCancel.Date:   in.Date,
	}))
	if err != nil {
		return
	}

	cancelCount := constant.UserDailyOrderCancelLimit
	if userOrderCancelEntity != nil {
		cancelCount -= userOrderCancelEntity.CancelCount
		if cancelCount < 0 {
			cancelCount = 0
		}
	}

	return &dto.UserOrderCancelOut{
		CancelCount: cancelCount,
	}, nil
}
