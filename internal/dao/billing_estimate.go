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

type BillingEstimateDao struct {
	*internal.BillingEstimateDao
	internal.BillingEstimateColumns
}

var BillingEstimate = func() *BillingEstimateDao {
	dao := internal.NewBillingEstimateDao()

	return &BillingEstimateDao{
		BillingEstimateDao:     dao,
		BillingEstimateColumns: dao.Columns(),
	}
}()

func (b *BillingEstimateDao) Ctx(ctx context.Context) *gdb.Model {
	model := b.BillingEstimateDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, b.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (b *BillingEstimateDao) Entity() *po.BillingEstimate {
	return nil
}
