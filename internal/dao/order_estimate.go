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

type OrderEstimateDao struct {
	*internal.OrderEstimateDao
	internal.OrderEstimateColumns
}

var OrderEstimate = func() *OrderEstimateDao {
	dao := internal.NewOrderEstimateDao()

	return &OrderEstimateDao{
		OrderEstimateDao:     dao,
		OrderEstimateColumns: dao.Columns(),
	}
}()

func (o *OrderEstimateDao) Ctx(ctx context.Context) *gdb.Model {
	model := o.OrderEstimateDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, o.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (o *OrderEstimateDao) Entity() *po.OrderEstimate {
	return nil
}
