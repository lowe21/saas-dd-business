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

type OrderModeDao struct {
	*internal.OrderModeDao
	internal.OrderModeColumns
}

var OrderMode = func() *OrderModeDao {
	dao := internal.NewOrderModeDao()

	return &OrderModeDao{
		OrderModeDao:     dao,
		OrderModeColumns: dao.Columns(),
	}
}()

func (o *OrderModeDao) Ctx(ctx context.Context) *gdb.Model {
	model := o.OrderModeDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, o.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (o *OrderModeDao) Entity() *po.OrderMode {
	return nil
}
