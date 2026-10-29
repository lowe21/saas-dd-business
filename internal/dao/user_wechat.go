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

type UserWechatDao struct {
	*internal.UserWechatDao
	internal.UserWechatColumns
}

var UserWechat = func() *UserWechatDao {
	dao := internal.NewUserWechatDao()

	return &UserWechatDao{
		UserWechatDao:     dao,
		UserWechatColumns: dao.Columns(),
	}
}()

func (u *UserWechatDao) Ctx(ctx context.Context) *gdb.Model {
	model := u.UserWechatDao.Ctx(ctx)
	if tx := gdb.TXFromCtx(ctx, u.Group()); tx != nil {
		model = model.TX(tx)
	}

	return model
}

func (u *UserWechatDao) Entity() *po.UserWechat {
	return nil
}
