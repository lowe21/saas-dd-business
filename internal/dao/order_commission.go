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

type OrderCommissionDao struct {
	*internal.OrderCommissionDao
	internal.OrderCommissionColumns
}

var OrderCommission = func() *OrderCommissionDao {
	dao := internal.NewOrderCommissionDao()

	return &OrderCommissionDao{
		OrderCommissionDao:     dao,
		OrderCommissionColumns: dao.Columns(),
	}
}()

func (o *OrderCommissionDao) Ctx(ctx context.Context) *gdb.Model {
	model := o.OrderCommissionDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, o.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (o *OrderCommissionDao) Entity() *po.OrderCommission {
	return nil
}
