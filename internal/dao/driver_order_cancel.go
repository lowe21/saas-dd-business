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

type DriverOrderCancelDao struct {
	*internal.DriverOrderCancelDao
	internal.DriverOrderCancelColumns
}

var DriverOrderCancel = func() *DriverOrderCancelDao {
	dao := internal.NewDriverOrderCancelDao()

	return &DriverOrderCancelDao{
		DriverOrderCancelDao:     dao,
		DriverOrderCancelColumns: dao.Columns(),
	}
}()

func (d *DriverOrderCancelDao) Ctx(ctx context.Context) *gdb.Model {
	model := d.DriverOrderCancelDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, d.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (d *DriverOrderCancelDao) Entity() *po.DriverOrderCancel {
	return nil
}
