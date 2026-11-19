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

type DriverStatisticsDailyDao struct {
	*internal.DriverStatisticsDailyDao
	internal.DriverStatisticsDailyColumns
}

var DriverStatisticsDaily = func() *DriverStatisticsDailyDao {
	dao := internal.NewDriverStatisticsDailyDao()

	return &DriverStatisticsDailyDao{
		DriverStatisticsDailyDao:     dao,
		DriverStatisticsDailyColumns: dao.Columns(),
	}
}()

func (d *DriverStatisticsDailyDao) Ctx(ctx context.Context) *gdb.Model {
	model := d.DriverStatisticsDailyDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, d.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (d *DriverStatisticsDailyDao) Entity() *po.DriverStatisticsDaily {
	return nil
}
