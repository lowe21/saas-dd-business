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

type UserOrderDao struct {
	*internal.UserOrderDao
	internal.UserOrderColumns
}

var UserOrder = func() *UserOrderDao {
	dao := internal.NewUserOrderDao()

	return &UserOrderDao{
		UserOrderDao:     dao,
		UserOrderColumns: dao.Columns(),
	}
}()

func (u *UserOrderDao) Ctx(ctx context.Context) *gdb.Model {
	model := u.UserOrderDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, u.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (u *UserOrderDao) Entity() *po.UserOrder {
	return nil
}
