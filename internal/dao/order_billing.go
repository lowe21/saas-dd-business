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

type OrderBillingDao struct {
	*internal.OrderBillingDao
	internal.OrderBillingColumns
}

var OrderBilling = func() *OrderBillingDao {
	dao := internal.NewOrderBillingDao()

	return &OrderBillingDao{
		OrderBillingDao:     dao,
		OrderBillingColumns: dao.Columns(),
	}
}()

func (o *OrderBillingDao) Ctx(ctx context.Context) *gdb.Model {
	model := o.OrderBillingDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, o.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (o *OrderBillingDao) Entity() *po.OrderBilling {
	return nil
}
