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

type OrderWaitingDao struct {
	*internal.OrderWaitingDao
	internal.OrderWaitingColumns
}

var OrderWaiting = func() *OrderWaitingDao {
	dao := internal.NewOrderWaitingDao()

	return &OrderWaitingDao{
		OrderWaitingDao:     dao,
		OrderWaitingColumns: dao.Columns(),
	}
}()

func (o *OrderWaitingDao) Ctx(ctx context.Context) *gdb.Model {
	model := o.OrderWaitingDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, o.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (o *OrderWaitingDao) Entity() *po.OrderWaiting {
	return nil
}
