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

type CacheDao struct {
	*internal.CacheDao
	internal.CacheColumns
}

var Cache = func() *CacheDao {
	dao := internal.NewCacheDao()

	return &CacheDao{
		CacheDao:     dao,
		CacheColumns: dao.Columns(),
	}
}()

func (c *CacheDao) Ctx(ctx context.Context) *gdb.Model {
	model := c.CacheDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, c.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (c *CacheDao) Entity() *po.Cache {
	return nil
}
