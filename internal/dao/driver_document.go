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

type DriverDocumentDao struct {
	*internal.DriverDocumentDao
	internal.DriverDocumentColumns
}

var DriverDocument = func() *DriverDocumentDao {
	dao := internal.NewDriverDocumentDao()

	return &DriverDocumentDao{
		DriverDocumentDao:     dao,
		DriverDocumentColumns: dao.Columns(),
	}
}()

func (d *DriverDocumentDao) Ctx(ctx context.Context) *gdb.Model {
	model := d.DriverDocumentDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, d.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (d *DriverDocumentDao) Entity() *po.DriverDocument {
	return nil
}
