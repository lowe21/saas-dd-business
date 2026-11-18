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

type DriverApplicationDao struct {
	*internal.DriverApplicationDao
	internal.DriverApplicationColumns
}

var DriverApplication = func() *DriverApplicationDao {
	dao := internal.NewDriverApplicationDao()

	return &DriverApplicationDao{
		DriverApplicationDao:     dao,
		DriverApplicationColumns: dao.Columns(),
	}
}()

func (d *DriverApplicationDao) Ctx(ctx context.Context) *gdb.Model {
	model := d.DriverApplicationDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, d.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (d *DriverApplicationDao) Entity() *po.DriverApplication {
	return nil
}
