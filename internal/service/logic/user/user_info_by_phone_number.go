package user

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"

	"github.com/lowe21/lxv/pkg/errcode"
	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// InfoByPhoneNumber 用户信息
//
// 参数:
//   - ctx: 上下文
//   - in.PhoneNumber: 手机号码
//
// 返回:
//   - out.UserID: 用户编号
//   - out.Name: 名称
//   - out.Gender: 性别；MALE=男，FEMALE=女
//   - out.TokenID: 令牌编号
//   - out.SessionKey: 会话密钥
//   - out.Status: 状态；NORMAL=正常，DISABLED=已禁用
//   - out.DisableReason: 禁用原因
//   - out.CreateReason: 创建原因
//   - out.Version: 乐观锁版本号
//   - err: 错误
func (u *User) InfoByPhoneNumber(ctx context.Context, in *dto.UserInfoByPhoneNumberIn) (out *dto.UserInfoByPhoneNumberOut, err error) {
	out, err = service.User().InfoByPhoneNumberOrNil(ctx, in)
	if err != nil {
		return
	}
	if out == nil {
		err = errcode.New(errcode.ErrValidationFailed, "用户不存在")
	}

	return
}

// InfoByPhoneNumberOrNil 用户信息，不存在则返回nil
//
// 参数:
//   - ctx: 上下文
//   - in.PhoneNumber: 手机号码
//
// 返回:
//   - out.UserID: 用户编号
//   - out.Name: 名称
//   - out.Gender: 性别；MALE=男，FEMALE=女
//   - out.TokenID: 令牌编号
//   - out.SessionKey: 会话密钥
//   - out.Status: 状态；NORMAL=正常，DISABLED=已禁用
//   - out.DisableReason: 禁用原因
//   - out.CreateReason: 创建原因
//   - out.Version: 乐观锁版本号
//   - err: 错误
func (u *User) InfoByPhoneNumberOrNil(ctx context.Context, in *dto.UserInfoByPhoneNumberIn) (out *dto.UserInfoByPhoneNumberOut, err error) {
	entity, err := model.FindOne[po.User](ctx, dao.User, model.WithUK(gdb.Map{
		dao.User.PhoneNumber: in.PhoneNumber,
	}))
	if err != nil || entity == nil {
		return
	}

	return &dto.UserInfoByPhoneNumberOut{
		UserID:        entity.UserId,
		Name:          entity.Name,
		Gender:        entity.Gender,
		TokenID:       entity.TokenId,
		SessionKey:    entity.SessionKey,
		Status:        entity.Status,
		DisableReason: entity.DisableReason,
		CreateReason:  entity.CreateReason,
		Version:       entity.Version,
	}, nil
}
