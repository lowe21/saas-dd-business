// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package dao

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"

	"saas-dd-business/internal/dao/internal"
	"saas-dd-business/internal/dao/po"
)

type UserOrderFriendDao struct {
	*internal.UserOrderFriendDao
	internal.UserOrderFriendColumns
}

var UserOrderFriend = func() *UserOrderFriendDao {
	dao := internal.NewUserOrderFriendDao()

	return &UserOrderFriendDao{
		UserOrderFriendDao:     dao,
		UserOrderFriendColumns: dao.Columns(),
	}
}()

func (u *UserOrderFriendDao) Ctx(ctx context.Context) *gdb.Model {
	model := u.UserOrderFriendDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, u.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (u *UserOrderFriendDao) Entity() *po.UserOrderFriend {
	return nil
}
