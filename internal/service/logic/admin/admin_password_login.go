package admin

import (
	"context"
	"uuid"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/guid"

	"github.com/lowe21/lxv/pkg/errcode"
	"github.com/lowe21/lxv/pkg/jwt"
	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/do"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// PasswordLogin 管理员密码登录
//
// 参数:
//   - ctx: 上下文
//   - in.PhoneNumber: 手机号码
//   - in.Password: 密码
//
// 返回:
//   - out.Token: 令牌
//   - out.Expires: 到期时间
//   - out.SessionKey: 会话密钥
//   - err: 错误
func (a *Admin) PasswordLogin(ctx context.Context, in *dto.AdminPasswordLoginIn) (out *dto.AdminPasswordLoginOut, err error) {
	adminInfoOut, err := service.Admin().InfoByPhoneNumberOrNil(ctx, &dto.AdminInfoByPhoneNumberIn{
		PhoneNumber: in.PhoneNumber,
	})
	if err != nil {
		return
	}
	if adminInfoOut == nil {
		err = errcode.New(errcode.ErrNotFound, "账号不存在")
		return
	}
	if adminInfoOut.Status == constant.AdminStatusDisabled {
		err = errcode.New(errcode.ErrValidationFailed, "账号已禁用")
		return
	}

	loginIP := ghttp.RequestFromCtx(ctx).GetClientIp()
	if adminInfoOut.IP != "" {
		if _, err = service.Admin().VerifyIP(ctx, &dto.AdminVerifyIPIn{
			LoginIP: loginIP,
			LastIP:  adminInfoOut.IP,
		}); err != nil {
			return
		}
	}

	if _, err = service.Admin().VerifyPassword(ctx, &dto.AdminVerifyPasswordIn{
		AdminID:        adminInfoOut.AdminID,
		Password:       in.Password,
		HashedPassword: adminInfoOut.Password,
	}); err != nil {
		return
	}

	tokenID := uuid.NewV7().String()
	sessionKey := guid.S()

	token, expires, err := jwt.Generate(&jwt.Payload{
		IdentityID:   adminInfoOut.AdminID,
		IdentityType: constant.IdentityTypeAdmin,
		TokenID:      tokenID,
		SessionKey:   sessionKey,
	})
	if err != nil {
		return
	}

	if err = model.UpdateOneOrFail[po.Admin](ctx, dao.Admin, &do.Admin{
		Ip:         loginIP,
		TokenId:    tokenID,
		SessionKey: sessionKey,
	}, model.WithUK(gdb.Map{
		dao.Admin.AdminId: adminInfoOut.AdminID,
	}), model.WithInvalidateUK(gdb.Map{
		dao.Admin.PhoneNumber: in.PhoneNumber,
	}), model.WithCondition(gdb.Map{
		dao.Admin.Status: constant.AdminStatusNormal,
	})); err != nil {
		if errcode.Is(err, errcode.ErrOperationFailed) {
			err = errcode.New(err, "登录失败")
		}
		return
	}

	return &dto.AdminPasswordLoginOut{
		Token:      token,
		Expires:    expires,
		SessionKey: sessionKey,
	}, nil
}
