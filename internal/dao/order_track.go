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

type OrderTrackDao struct {
	*internal.OrderTrackDao
	internal.OrderTrackColumns
}

var OrderTrack = func() *OrderTrackDao {
	dao := internal.NewOrderTrackDao()

	return &OrderTrackDao{
		OrderTrackDao:     dao,
		OrderTrackColumns: dao.Columns(),
	}
}()

func (o *OrderTrackDao) Ctx(ctx context.Context) *gdb.Model {
	model := o.OrderTrackDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, o.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (o *OrderTrackDao) Entity() *po.OrderTrack {
	return nil
}
