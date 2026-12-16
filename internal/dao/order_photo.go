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

type OrderPhotoDao struct {
	*internal.OrderPhotoDao
	internal.OrderPhotoColumns
}

var OrderPhoto = func() *OrderPhotoDao {
	dao := internal.NewOrderPhotoDao()

	return &OrderPhotoDao{
		OrderPhotoDao:     dao,
		OrderPhotoColumns: dao.Columns(),
	}
}()

func (o *OrderPhotoDao) Ctx(ctx context.Context) *gdb.Model {
	model := o.OrderPhotoDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, o.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (o *OrderPhotoDao) Entity() *po.OrderPhoto {
	return nil
}
