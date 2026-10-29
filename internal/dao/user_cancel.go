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

type UserCancelDao struct {
	*internal.UserCancelDao
	internal.UserCancelColumns
}

var UserCancel = func() *UserCancelDao {
	dao := internal.NewUserCancelDao()

	return &UserCancelDao{
		UserCancelDao:     dao,
		UserCancelColumns: dao.Columns(),
	}
}()

func (u *UserCancelDao) Ctx(ctx context.Context) *gdb.Model {
	model := u.UserCancelDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, u.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (u *UserCancelDao) Entity() *po.UserCancel {
	return nil
}
