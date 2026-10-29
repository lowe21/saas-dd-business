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

type UserSettingDao struct {
	*internal.UserSettingDao
	internal.UserSettingColumns
}

var UserSetting = func() *UserSettingDao {
	dao := internal.NewUserSettingDao()

	return &UserSettingDao{
		UserSettingDao:     dao,
		UserSettingColumns: dao.Columns(),
	}
}()

func (u *UserSettingDao) Ctx(ctx context.Context) *gdb.Model {
	model := u.UserSettingDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, u.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (u *UserSettingDao) Entity() *po.UserSetting {
	return nil
}
