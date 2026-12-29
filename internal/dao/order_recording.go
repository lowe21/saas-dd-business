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

type OrderRecordingDao struct {
	*internal.OrderRecordingDao
	internal.OrderRecordingColumns
}

var OrderRecording = func() *OrderRecordingDao {
	dao := internal.NewOrderRecordingDao()

	return &OrderRecordingDao{
		OrderRecordingDao:     dao,
		OrderRecordingColumns: dao.Columns(),
	}
}()

func (o *OrderRecordingDao) Ctx(ctx context.Context) *gdb.Model {
	model := o.OrderRecordingDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, o.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (o *OrderRecordingDao) Entity() *po.OrderRecording {
	return nil
}
