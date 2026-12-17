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

type AdminDao struct {
	*internal.AdminDao
	internal.AdminColumns
}

var Admin = func() *AdminDao {
	dao := internal.NewAdminDao()

	return &AdminDao{
		AdminDao:     dao,
		AdminColumns: dao.Columns(),
	}
}()

func (a *AdminDao) Ctx(ctx context.Context) *gdb.Model {
	model := a.AdminDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, a.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (a *AdminDao) Entity() *po.Admin {
	return nil
}
