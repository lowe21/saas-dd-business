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

type UserAddressDao struct {
	*internal.UserAddressDao
	internal.UserAddressColumns
}

var UserAddress = func() *UserAddressDao {
	dao := internal.NewUserAddressDao()

	return &UserAddressDao{
		UserAddressDao:     dao,
		UserAddressColumns: dao.Columns(),
	}
}()

func (u *UserAddressDao) Ctx(ctx context.Context) *gdb.Model {
	model := u.UserAddressDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, u.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (u *UserAddressDao) Entity() *po.UserAddress {
	return nil
}
