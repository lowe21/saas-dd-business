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

type UserDao struct {
	*internal.UserDao
	internal.UserColumns
}

var User = func() *UserDao {
	dao := internal.NewUserDao()

	return &UserDao{
		UserDao:     dao,
		UserColumns: dao.Columns(),
	}
}()

func (u *UserDao) Ctx(ctx context.Context) *gdb.Model {
	model := u.UserDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, u.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (u *UserDao) Entity() *po.User {
	return nil
}
