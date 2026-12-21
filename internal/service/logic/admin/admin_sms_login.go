package admin

import (
	"context"
	"uuid"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gtime"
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

// SMSLogin 管理员短信登录
//
// 参数:
//   - ctx: 上下文
//   - in.PhoneNumber: 手机号码
//   - in.SMSCode: 短信验证码
//
// 返回:
//   - out.Token: 令牌
//   - out.Expires: 到期时间
//   - out.SessionKey: 会话密钥
//   - err: 错误
func (a *Admin) SMSLogin(ctx context.Context, in *dto.AdminSMSLoginIn) (out *dto.AdminSMSLoginOut, err error) {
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

	if _, err = service.Admin().VerifySMSCode(ctx, &dto.AdminVerifySMSCodeIn{
		AdminID: adminInfoOut.AdminID,
		SMSCode: in.SMSCode,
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

	if err = model.Transaction[po.Admin](ctx, dao.Admin, func(ctx context.Context, _ gdb.TX) (err error) {
		if err = model.UpdateOneOrFail[po.Admin](ctx, dao.Admin, &do.Admin{
			Ip:         ghttp.RequestFromCtx(ctx).GetClientIp(),
			TokenId:    tokenID,
			SessionKey: sessionKey,
		}, model.WithUK(gdb.Map{
			dao.Admin.AdminId: adminInfoOut.AdminID,
		}), model.WithInvalidateUK(gdb.Map{
			dao.Admin.PhoneNumber: in.PhoneNumber,
		}), model.WithCondition(gdb.Map{
			dao.Admin.Status: constant.AdminStatusNormal,
		})); err != nil {
			return
		}

		now := gtime.Now()

		err = model.UpdateOneOrFail[po.AdminSms](ctx, dao.AdminSms, &do.AdminSms{
			SmsCode:   "",
			ExpiredAt: now,
		}, model.WithUK(gdb.Map{
			dao.AdminSms.AdminId: adminInfoOut.AdminID,
		}), model.WithCondition(gdb.Map{
			dao.AdminSms.SmsCode:                  in.SMSCode,
			model.WhereGT(dao.AdminSms.ExpiredAt): now,
		}))
		return
	}); err != nil {
		if errcode.Is(err, errcode.ErrOperationFailed) {
			err = errcode.New(err, "登录失败")
		}
		return
	}

	return &dto.AdminSMSLoginOut{
		Token:      token,
		Expires:    expires,
		SessionKey: sessionKey,
	}, nil
}
