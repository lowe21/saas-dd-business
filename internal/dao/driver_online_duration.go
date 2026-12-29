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

type DriverOnlineDurationDao struct {
	*internal.DriverOnlineDurationDao
	internal.DriverOnlineDurationColumns
}

var DriverOnlineDuration = func() *DriverOnlineDurationDao {
	dao := internal.NewDriverOnlineDurationDao()

	return &DriverOnlineDurationDao{
		DriverOnlineDurationDao:     dao,
		DriverOnlineDurationColumns: dao.Columns(),
	}
}()

func (d *DriverOnlineDurationDao) Ctx(ctx context.Context) *gdb.Model {
	model := d.DriverOnlineDurationDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, d.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (d *DriverOnlineDurationDao) Entity() *po.DriverOnlineDuration {
	return nil
}
