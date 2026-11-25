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

type OrderLogDao struct {
	*internal.OrderLogDao
	internal.OrderLogColumns
}

var OrderLog = func() *OrderLogDao {
	dao := internal.NewOrderLogDao()

	return &OrderLogDao{
		OrderLogDao:     dao,
		OrderLogColumns: dao.Columns(),
	}
}()

func (o *OrderLogDao) Ctx(ctx context.Context) *gdb.Model {
	model := o.OrderLogDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, o.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (o *OrderLogDao) Entity() *po.OrderLog {
	return nil
}
