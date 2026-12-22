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

type DriverEmploymentDao struct {
	*internal.DriverEmploymentDao
	internal.DriverEmploymentColumns
}

var DriverEmployment = func() *DriverEmploymentDao {
	dao := internal.NewDriverEmploymentDao()

	return &DriverEmploymentDao{
		DriverEmploymentDao:     dao,
		DriverEmploymentColumns: dao.Columns(),
	}
}()

func (d *DriverEmploymentDao) Ctx(ctx context.Context) *gdb.Model {
	model := d.DriverEmploymentDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, d.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (d *DriverEmploymentDao) Entity() *po.DriverEmployment {
	return nil
}
