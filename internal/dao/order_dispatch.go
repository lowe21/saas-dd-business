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

type OrderDispatchDao struct {
	*internal.OrderDispatchDao
	internal.OrderDispatchColumns
}

var OrderDispatch = func() *OrderDispatchDao {
	dao := internal.NewOrderDispatchDao()

	return &OrderDispatchDao{
		OrderDispatchDao:     dao,
		OrderDispatchColumns: dao.Columns(),
	}
}()

func (o *OrderDispatchDao) Ctx(ctx context.Context) *gdb.Model {
	model := o.OrderDispatchDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, o.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (o *OrderDispatchDao) Entity() *po.OrderDispatch {
	return nil
}
