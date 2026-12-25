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

type DriverAccountLogDao struct {
	*internal.DriverAccountLogDao
	internal.DriverAccountLogColumns
}

var DriverAccountLog = func() *DriverAccountLogDao {
	dao := internal.NewDriverAccountLogDao()

	return &DriverAccountLogDao{
		DriverAccountLogDao:     dao,
		DriverAccountLogColumns: dao.Columns(),
	}
}()

func (d *DriverAccountLogDao) Ctx(ctx context.Context) *gdb.Model {
	model := d.DriverAccountLogDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, d.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (d *DriverAccountLogDao) Entity() *po.DriverAccountLog {
	return nil
}
