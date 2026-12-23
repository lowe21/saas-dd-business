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

type DriverEmploymentSignupDao struct {
	*internal.DriverEmploymentSignupDao
	internal.DriverEmploymentSignupColumns
}

var DriverEmploymentSignup = func() *DriverEmploymentSignupDao {
	dao := internal.NewDriverEmploymentSignupDao()

	return &DriverEmploymentSignupDao{
		DriverEmploymentSignupDao:     dao,
		DriverEmploymentSignupColumns: dao.Columns(),
	}
}()

func (d *DriverEmploymentSignupDao) Ctx(ctx context.Context) *gdb.Model {
	model := d.DriverEmploymentSignupDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, d.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (d *DriverEmploymentSignupDao) Entity() *po.DriverEmploymentSignup {
	return nil
}
