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

type RegionFenceDao struct {
	*internal.RegionFenceDao
	internal.RegionFenceColumns
}

var RegionFence = func() *RegionFenceDao {
	dao := internal.NewRegionFenceDao()

	return &RegionFenceDao{
		RegionFenceDao:     dao,
		RegionFenceColumns: dao.Columns(),
	}
}()

func (r *RegionFenceDao) Ctx(ctx context.Context) *gdb.Model {
	model := r.RegionFenceDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, r.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (r *RegionFenceDao) Entity() *po.RegionFence {
	return nil
}
