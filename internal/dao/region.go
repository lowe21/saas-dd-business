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

type RegionDao struct {
	*internal.RegionDao
	internal.RegionColumns
}

var Region = func() *RegionDao {
	dao := internal.NewRegionDao()

	return &RegionDao{
		RegionDao:     dao,
		RegionColumns: dao.Columns(),
	}
}()

func (r *RegionDao) Ctx(ctx context.Context) *gdb.Model {
	model := r.RegionDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, r.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (r *RegionDao) Entity() *po.Region {
	return nil
}
