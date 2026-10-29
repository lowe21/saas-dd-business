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

type OrderDao struct {
	*internal.OrderDao
	internal.OrderColumns
}

var Order = func() *OrderDao {
	dao := internal.NewOrderDao()

	return &OrderDao{
		OrderDao:     dao,
		OrderColumns: dao.Columns(),
	}
}()

func (o *OrderDao) Ctx(ctx context.Context) *gdb.Model {
	model := o.OrderDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, o.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (o *OrderDao) Entity() *po.Order {
	return nil
}
