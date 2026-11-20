package user

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service/dto"
)

// UrgentContactDelete 用户删除紧急联系人
//
// 参数:
//   - ctx: 上下文
//   - in.UserID: 用户编号
//   - in.PhoneNumber: 紧急联系人手机号码
//
// 返回:
//   - out: 无
//   - err: 错误
func (u *User) UrgentContactDelete(ctx context.Context, in *dto.UserUrgentContactDeleteIn) (out *dto.UserUrgentContactDeleteOut, err error) {
	if err = model.Transaction[po.UserUrgentContact](ctx, dao.UserUrgentContact, func(ctx context.Context, _ gdb.TX) (err error) {
		if _, err = model.FindOne[po.User](ctx, dao.User, model.WithUK(gdb.Map{
			dao.User.UserId: in.UserID,
		}), model.WithForUpdate()); err != nil {
			return
		}

		_, err = model.DeleteOne[po.UserUrgentContact](ctx, dao.UserUrgentContact, model.WithUK(gdb.Map{
			dao.UserUrgentContact.UserId:      in.UserID,
			dao.UserUrgentContact.PhoneNumber: in.PhoneNumber,
		}))
		return
	}); err != nil {
		return
	}

	return &dto.UserUrgentContactDeleteOut{}, nil
}
