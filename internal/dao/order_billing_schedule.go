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

type OrderBillingScheduleDao struct {
	*internal.OrderBillingScheduleDao
	internal.OrderBillingScheduleColumns
}

var OrderBillingSchedule = func() *OrderBillingScheduleDao {
	dao := internal.NewOrderBillingScheduleDao()

	return &OrderBillingScheduleDao{
		OrderBillingScheduleDao:     dao,
		OrderBillingScheduleColumns: dao.Columns(),
	}
}()

func (o *OrderBillingScheduleDao) Ctx(ctx context.Context) *gdb.Model {
	model := o.OrderBillingScheduleDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, o.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (o *OrderBillingScheduleDao) Entity() *po.OrderBillingSchedule {
	return nil
}
