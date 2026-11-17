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

// Info 用户信息
//
// 参数:
//   - ctx: 上下文
//   - in.UserID: 用户编号
//
// 返回:
//   - out.PhoneNumber: 手机号码
//   - out.Name: 名称
//   - out.Gender: 性别；MALE=男，FEMALE=女
//   - out.TokenID: 令牌编号
//   - out.SessionKey: 会话密钥
//   - out.Status: 状态；NORMAL=正常，DISABLED=已禁用
//   - out.DisableReason: 禁用原因
//   - out.CreateReason: 创建原因
//   - out.CreatedAt: 创建时间
//   - out.UpdatedAt: 更新时间
//   - out.Version: 乐观锁版本号
//   - err: 错误
func (u *User) Info(ctx context.Context, in *dto.UserInfoIn) (out *dto.UserInfoOut, err error) {
	userInfoOut, err := service.User().InfoOrNil(ctx, in)
	if err != nil {
		return
	}
	if userInfoOut == nil {
		err = errcode.New(errcode.ErrValidationFailed, "用户不存在")
		return
	}

	return userInfoOut, nil
}

// InfoOrNil 用户信息，不存在则返回nil
//
// 参数:
//   - ctx: 上下文
//   - in.UserID: 用户编号
//
// 返回:
//   - out.PhoneNumber: 手机号码
//   - out.Name: 名称
//   - out.Gender: 性别；MALE=男，FEMALE=女
//   - out.TokenID: 令牌编号
//   - out.SessionKey: 会话密钥
//   - out.Status: 状态；NORMAL=正常，DISABLED=已禁用
//   - out.DisableReason: 禁用原因
//   - out.CreateReason: 创建原因
//   - out.CreatedAt: 创建时间
//   - out.UpdatedAt: 更新时间
//   - out.Version: 乐观锁版本号
//   - err: 错误
func (u *User) InfoOrNil(ctx context.Context, in *dto.UserInfoIn) (out *dto.UserInfoOut, err error) {
	userEntity, err := model.FindOne[po.User](ctx, dao.User, model.WithUK(gdb.Map{
		dao.User.UserId: in.UserID,
	}))
	if err != nil || userEntity == nil {
		return
	}

	return &dto.UserInfoOut{
		PhoneNumber:   userEntity.PhoneNumber,
		Name:          userEntity.Name,
		Gender:        userEntity.Gender,
		TokenID:       userEntity.TokenId,
		SessionKey:    userEntity.SessionKey,
		Status:        userEntity.Status,
		DisableReason: userEntity.DisableReason,
		CreateReason:  userEntity.CreateReason,
		CreatedAt:     userEntity.CreatedAt,
		UpdatedAt:     userEntity.UpdatedAt,
		Version:       userEntity.Version,
	}, nil
}
