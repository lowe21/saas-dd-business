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

type DriverEmploymentSignupLogDao struct {
	*internal.DriverEmploymentSignupLogDao
	internal.DriverEmploymentSignupLogColumns
}

var DriverEmploymentSignupLog = func() *DriverEmploymentSignupLogDao {
	dao := internal.NewDriverEmploymentSignupLogDao()

	return &DriverEmploymentSignupLogDao{
		DriverEmploymentSignupLogDao:     dao,
		DriverEmploymentSignupLogColumns: dao.Columns(),
	}
}()

func (d *DriverEmploymentSignupLogDao) Ctx(ctx context.Context) *gdb.Model {
	model := d.DriverEmploymentSignupLogDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, d.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (d *DriverEmploymentSignupLogDao) Entity() *po.DriverEmploymentSignupLog {
	return nil
}
