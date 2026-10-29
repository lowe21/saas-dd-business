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

type BillingRuleDao struct {
	*internal.BillingRuleDao
	internal.BillingRuleColumns
}

var BillingRule = func() *BillingRuleDao {
	dao := internal.NewBillingRuleDao()

	return &BillingRuleDao{
		BillingRuleDao:     dao,
		BillingRuleColumns: dao.Columns(),
	}
}()

func (b *BillingRuleDao) Ctx(ctx context.Context) *gdb.Model {
	model := b.BillingRuleDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, b.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (b *BillingRuleDao) Entity() *po.BillingRule {
	return nil
}
