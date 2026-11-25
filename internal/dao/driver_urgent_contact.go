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

type DriverUrgentContactDao struct {
	*internal.DriverUrgentContactDao
	internal.DriverUrgentContactColumns
}

var DriverUrgentContact = func() *DriverUrgentContactDao {
	dao := internal.NewDriverUrgentContactDao()

	return &DriverUrgentContactDao{
		DriverUrgentContactDao:     dao,
		DriverUrgentContactColumns: dao.Columns(),
	}
}()

func (d *DriverUrgentContactDao) Ctx(ctx context.Context) *gdb.Model {
	model := d.DriverUrgentContactDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, d.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (d *DriverUrgentContactDao) Entity() *po.DriverUrgentContact {
	return nil
}
