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

type OrderEvaluateDao struct {
	*internal.OrderEvaluateDao
	internal.OrderEvaluateColumns
}

var OrderEvaluate = func() *OrderEvaluateDao {
	dao := internal.NewOrderEvaluateDao()

	return &OrderEvaluateDao{
		OrderEvaluateDao:     dao,
		OrderEvaluateColumns: dao.Columns(),
	}
}()

func (o *OrderEvaluateDao) Ctx(ctx context.Context) *gdb.Model {
	model := o.OrderEvaluateDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, o.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (o *OrderEvaluateDao) Entity() *po.OrderEvaluate {
	return nil
}
