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

type DriverAccountDao struct {
	*internal.DriverAccountDao
	internal.DriverAccountColumns
}

var DriverAccount = func() *DriverAccountDao {
	dao := internal.NewDriverAccountDao()

	return &DriverAccountDao{
		DriverAccountDao:     dao,
		DriverAccountColumns: dao.Columns(),
	}
}()

func (d *DriverAccountDao) Ctx(ctx context.Context) *gdb.Model {
	model := d.DriverAccountDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, d.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (d *DriverAccountDao) Entity() *po.DriverAccount {
	return nil
}
