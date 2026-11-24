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

type OrderActiveDao struct {
	*internal.OrderActiveDao
	internal.OrderActiveColumns
}

var OrderActive = func() *OrderActiveDao {
	dao := internal.NewOrderActiveDao()

	return &OrderActiveDao{
		OrderActiveDao:     dao,
		OrderActiveColumns: dao.Columns(),
	}
}()

func (o *OrderActiveDao) Ctx(ctx context.Context) *gdb.Model {
	model := o.OrderActiveDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, o.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (o *OrderActiveDao) Entity() *po.OrderActive {
	return nil
}
