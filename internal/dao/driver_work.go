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

type DriverWorkDao struct {
	*internal.DriverWorkDao
	internal.DriverWorkColumns
}

var DriverWork = func() *DriverWorkDao {
	dao := internal.NewDriverWorkDao()

	return &DriverWorkDao{
		DriverWorkDao:     dao,
		DriverWorkColumns: dao.Columns(),
	}
}()

func (d *DriverWorkDao) Ctx(ctx context.Context) *gdb.Model {
	model := d.DriverWorkDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, d.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (d *DriverWorkDao) Entity() *po.DriverWork {
	return nil
}
