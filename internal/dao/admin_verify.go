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

type AdminVerifyDao struct {
	*internal.AdminVerifyDao
	internal.AdminVerifyColumns
}

var AdminVerify = func() *AdminVerifyDao {
	dao := internal.NewAdminVerifyDao()

	return &AdminVerifyDao{
		AdminVerifyDao:     dao,
		AdminVerifyColumns: dao.Columns(),
	}
}()

func (a *AdminVerifyDao) Ctx(ctx context.Context) *gdb.Model {
	model := a.AdminVerifyDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, a.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (a *AdminVerifyDao) Entity() *po.AdminVerify {
	return nil
}
