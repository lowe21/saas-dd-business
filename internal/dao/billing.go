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

type BillingDao struct {
	*internal.BillingDao
	internal.BillingColumns
}

var Billing = func() *BillingDao {
	dao := internal.NewBillingDao()

	return &BillingDao{
		BillingDao:     dao,
		BillingColumns: dao.Columns(),
	}
}()

func (b *BillingDao) Ctx(ctx context.Context) *gdb.Model {
	model := b.BillingDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, b.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (b *BillingDao) Entity() *po.Billing {
	return nil
}
