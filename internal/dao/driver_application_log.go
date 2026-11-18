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

type DriverApplicationLogDao struct {
	*internal.DriverApplicationLogDao
	internal.DriverApplicationLogColumns
}

var DriverApplicationLog = func() *DriverApplicationLogDao {
	dao := internal.NewDriverApplicationLogDao()

	return &DriverApplicationLogDao{
		DriverApplicationLogDao:     dao,
		DriverApplicationLogColumns: dao.Columns(),
	}
}()

func (d *DriverApplicationLogDao) Ctx(ctx context.Context) *gdb.Model {
	model := d.DriverApplicationLogDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, d.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (d *DriverApplicationLogDao) Entity() *po.DriverApplicationLog {
	return nil
}
