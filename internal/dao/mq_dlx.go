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

type MqDlxDao struct {
	*internal.MqDlxDao
	internal.MqDlxColumns
}

var MqDlx = func() *MqDlxDao {
	dao := internal.NewMqDlxDao()

	return &MqDlxDao{
		MqDlxDao:     dao,
		MqDlxColumns: dao.Columns(),
	}
}()

func (m *MqDlxDao) Ctx(ctx context.Context) *gdb.Model {
	model := m.MqDlxDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, m.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (m *MqDlxDao) Entity() *po.MqDlx {
	return nil
}
