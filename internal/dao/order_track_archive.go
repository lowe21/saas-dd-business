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

type OrderTrackArchiveDao struct {
	*internal.OrderTrackArchiveDao
	internal.OrderTrackArchiveColumns
}

var OrderTrackArchive = func() *OrderTrackArchiveDao {
	dao := internal.NewOrderTrackArchiveDao()

	return &OrderTrackArchiveDao{
		OrderTrackArchiveDao:     dao,
		OrderTrackArchiveColumns: dao.Columns(),
	}
}()

func (o *OrderTrackArchiveDao) Ctx(ctx context.Context) *gdb.Model {
	model := o.OrderTrackArchiveDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, o.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (o *OrderTrackArchiveDao) Entity() *po.OrderTrackArchive {
	return nil
}
