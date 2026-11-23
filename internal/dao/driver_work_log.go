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

type DriverWorkLogDao struct {
	*internal.DriverWorkLogDao
	internal.DriverWorkLogColumns
}

var DriverWorkLog = func() *DriverWorkLogDao {
	dao := internal.NewDriverWorkLogDao()

	return &DriverWorkLogDao{
		DriverWorkLogDao:     dao,
		DriverWorkLogColumns: dao.Columns(),
	}
}()

func (d *DriverWorkLogDao) Ctx(ctx context.Context) *gdb.Model {
	model := d.DriverWorkLogDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, d.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (d *DriverWorkLogDao) Entity() *po.DriverWorkLog {
	return nil
}
