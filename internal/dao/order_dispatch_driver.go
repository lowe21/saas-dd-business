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

type OrderDispatchDriverDao struct {
	*internal.OrderDispatchDriverDao
	internal.OrderDispatchDriverColumns
}

var OrderDispatchDriver = func() *OrderDispatchDriverDao {
	dao := internal.NewOrderDispatchDriverDao()

	return &OrderDispatchDriverDao{
		OrderDispatchDriverDao:     dao,
		OrderDispatchDriverColumns: dao.Columns(),
	}
}()

func (o *OrderDispatchDriverDao) Ctx(ctx context.Context) *gdb.Model {
	model := o.OrderDispatchDriverDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, o.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (o *OrderDispatchDriverDao) Entity() *po.OrderDispatchDriver {
	return nil
}
