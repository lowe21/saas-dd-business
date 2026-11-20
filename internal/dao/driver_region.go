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

type DriverRegionDao struct {
	*internal.DriverRegionDao
	internal.DriverRegionColumns
}

var DriverRegion = func() *DriverRegionDao {
	dao := internal.NewDriverRegionDao()

	return &DriverRegionDao{
		DriverRegionDao:     dao,
		DriverRegionColumns: dao.Columns(),
	}
}()

func (d *DriverRegionDao) Ctx(ctx context.Context) *gdb.Model {
	model := d.DriverRegionDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, d.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (d *DriverRegionDao) Entity() *po.DriverRegion {
	return nil
}
