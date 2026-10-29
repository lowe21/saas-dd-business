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

type UserAccountDao struct {
	*internal.UserAccountDao
	internal.UserAccountColumns
}

var UserAccount = func() *UserAccountDao {
	dao := internal.NewUserAccountDao()

	return &UserAccountDao{
		UserAccountDao:     dao,
		UserAccountColumns: dao.Columns(),
	}
}()

func (u *UserAccountDao) Ctx(ctx context.Context) *gdb.Model {
	model := u.UserAccountDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, u.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (u *UserAccountDao) Entity() *po.UserAccount {
	return nil
}
