package user

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/database/gdb"

	"github.com/lowe21/lxv/pkg/errcode"
	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/do"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// UrgentContactAdd 用户添加紧急联系人
//
// 参数:
//   - ctx: 上下文
//   - in.UserID: 用户编号
//   - in.PhoneNumber: 紧急联系人手机号码
//   - in.Name: 紧急联系人名称
//
// 返回:
//   - out: 无
//   - err: 错误
func (u *User) UrgentContactAdd(ctx context.Context, in *dto.UserUrgentContactAddIn) (out *dto.UserUrgentContactAddOut, err error) {
	userInfoOut, err := service.User().Info(ctx, &dto.UserInfoIn{
		UserID: in.UserID,
	})
	if err != nil {
		return
	}
	if userInfoOut.PhoneNumber == in.PhoneNumber {
		err = errcode.New(errcode.ErrValidationFailed, "不能把自己添加为紧急联系人")
		return
	}

	if err = model.Transaction[po.UserUrgentContact](ctx, dao.UserUrgentContact, func(ctx context.Context, _ gdb.TX) (err error) {
		if err = model.UpdateOneOrFail[po.User](ctx, dao.User, &do.User{
			Version: model.Increment(dao.User.Version, 1),
		}, model.WithUK(gdb.Map{
			dao.User.UserId: in.UserID,
		}), model.WithInvalidateUK(gdb.Map{
			dao.User.PhoneNumber: userInfoOut.PhoneNumber,
		}), model.WithCondition(gdb.Map{
			dao.User.Version: userInfoOut.Version,
		})); err != nil {
			return
		}

		entities, err := model.FindAll[po.UserUrgentContact](ctx, dao.UserUrgentContact, model.WithFields(
			dao.UserUrgentContact.PhoneNumber,
		), model.WithCondition(gdb.Map{
			dao.UserUrgentContact.UserId: in.UserID,
		}))
		if err != nil {
			return
		}

		exist := false
		for _, entity := range entities {
			if entity.PhoneNumber == in.PhoneNumber {
				exist = true
				break
			}
		}

		if !exist && len(entities) >= constant.UserUrgentContactLimit {
			return errcode.New(errcode.ErrValidationFailed, fmt.Sprintf("最多只能添加%d名紧急联系人", constant.UserUrgentContactLimit))
		}

		_, err = model.Insert[po.UserUrgentContact](ctx, dao.UserUrgentContact, &do.UserUrgentContact{
			UserId:      in.UserID,
			PhoneNumber: in.PhoneNumber,
			Name:        in.Name,
		}, model.WithInvalidateUK(gdb.Map{
			dao.UserUrgentContact.UserId:      in.UserID,
			dao.UserUrgentContact.PhoneNumber: in.PhoneNumber,
		}), model.WithDuplicate(gdb.Map{
			dao.UserUrgentContact.Name: dao.UserUrgentContact.Name,
		}))
		return
	}); err != nil {
		return
	}

	return &dto.UserUrgentContactAddOut{}, nil
}
