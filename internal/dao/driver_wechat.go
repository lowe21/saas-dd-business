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

type DriverWechatDao struct {
	*internal.DriverWechatDao
	internal.DriverWechatColumns
}

var DriverWechat = func() *DriverWechatDao {
	dao := internal.NewDriverWechatDao()

	return &DriverWechatDao{
		DriverWechatDao:     dao,
		DriverWechatColumns: dao.Columns(),
	}
}()

func (d *DriverWechatDao) Ctx(ctx context.Context) *gdb.Model {
	model := d.DriverWechatDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, d.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (d *DriverWechatDao) Entity() *po.DriverWechat {
	return nil
}
