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

type OrderDispatchScheduleDao struct {
	*internal.OrderDispatchScheduleDao
	internal.OrderDispatchScheduleColumns
}

var OrderDispatchSchedule = func() *OrderDispatchScheduleDao {
	dao := internal.NewOrderDispatchScheduleDao()

	return &OrderDispatchScheduleDao{
		OrderDispatchScheduleDao:     dao,
		OrderDispatchScheduleColumns: dao.Columns(),
	}
}()

func (o *OrderDispatchScheduleDao) Ctx(ctx context.Context) *gdb.Model {
	model := o.OrderDispatchScheduleDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, o.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (o *OrderDispatchScheduleDao) Entity() *po.OrderDispatchSchedule {
	return nil
}
