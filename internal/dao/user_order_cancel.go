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

type UserOrderCancelDao struct {
	*internal.UserOrderCancelDao
	internal.UserOrderCancelColumns
}

var UserOrderCancel = func() *UserOrderCancelDao {
	dao := internal.NewUserOrderCancelDao()

	return &UserOrderCancelDao{
		UserOrderCancelDao:     dao,
		UserOrderCancelColumns: dao.Columns(),
	}
}()

func (u *UserOrderCancelDao) Ctx(ctx context.Context) *gdb.Model {
	model := u.UserOrderCancelDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, u.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (u *UserOrderCancelDao) Entity() *po.UserOrderCancel {
	return nil
}
