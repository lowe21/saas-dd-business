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

type UserOrderCurrentDao struct {
	*internal.UserOrderCurrentDao
	internal.UserOrderCurrentColumns
}

var UserOrderCurrent = func() *UserOrderCurrentDao {
	dao := internal.NewUserOrderCurrentDao()

	return &UserOrderCurrentDao{
		UserOrderCurrentDao:     dao,
		UserOrderCurrentColumns: dao.Columns(),
	}
}()

func (u *UserOrderCurrentDao) Ctx(ctx context.Context) *gdb.Model {
	model := u.UserOrderCurrentDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, u.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (u *UserOrderCurrentDao) Entity() *po.UserOrderCurrent {
	return nil
}
