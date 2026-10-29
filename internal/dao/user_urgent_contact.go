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

type UserUrgentContactDao struct {
	*internal.UserUrgentContactDao
	internal.UserUrgentContactColumns
}

var UserUrgentContact = func() *UserUrgentContactDao {
	dao := internal.NewUserUrgentContactDao()

	return &UserUrgentContactDao{
		UserUrgentContactDao:     dao,
		UserUrgentContactColumns: dao.Columns(),
	}
}()

func (u *UserUrgentContactDao) Ctx(ctx context.Context) *gdb.Model {
	model := u.UserUrgentContactDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, u.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (u *UserUrgentContactDao) Entity() *po.UserUrgentContact {
	return nil
}
