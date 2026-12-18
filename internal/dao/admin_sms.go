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

type AdminSmsDao struct {
	*internal.AdminSmsDao
	internal.AdminSmsColumns
}

var AdminSms = func() *AdminSmsDao {
	dao := internal.NewAdminSmsDao()

	return &AdminSmsDao{
		AdminSmsDao:     dao,
		AdminSmsColumns: dao.Columns(),
	}
}()

func (a *AdminSmsDao) Ctx(ctx context.Context) *gdb.Model {
	model := a.AdminSmsDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, a.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (a *AdminSmsDao) Entity() *po.AdminSms {
	return nil
}
