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

type DriverDao struct {
	*internal.DriverDao
	internal.DriverColumns
}

var Driver = func() *DriverDao {
	dao := internal.NewDriverDao()

	return &DriverDao{
		DriverDao:     dao,
		DriverColumns: dao.Columns(),
	}
}()

func (d *DriverDao) Ctx(ctx context.Context) *gdb.Model {
	model := d.DriverDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, d.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (d *DriverDao) Entity() *po.Driver {
	return nil
}
