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

type UserAccountLogDao struct {
	*internal.UserAccountLogDao
	internal.UserAccountLogColumns
}

var UserAccountLog = func() *UserAccountLogDao {
	dao := internal.NewUserAccountLogDao()

	return &UserAccountLogDao{
		UserAccountLogDao:     dao,
		UserAccountLogColumns: dao.Columns(),
	}
}()

func (u *UserAccountLogDao) Ctx(ctx context.Context) *gdb.Model {
	model := u.UserAccountLogDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, u.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (u *UserAccountLogDao) Entity() *po.UserAccountLog {
	return nil
}
