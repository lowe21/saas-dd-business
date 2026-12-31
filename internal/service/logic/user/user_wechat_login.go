package user

import (
	"context"
	"time"
	"uuid"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/guid"

	"github.com/lowe21/lxv/pkg/errcode"
	"github.com/lowe21/lxv/pkg/jwt"
	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/do"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/sdk/wechat/user/mini_program"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
	"saas-dd-business/util"
)

// WechatLogin 用户微信登录
//
// 参数:
//   - ctx: 上下文
//   - in.Code: 凭证
//   - in.EncryptedData: 加密数据
//   - in.IV: 初始化向量
//
// 返回:
//   - out.Token: 令牌
//   - out.Expires: 到期时间
//   - out.SessionKey: 会话密钥
//   - err: 错误
func (u *User) WechatLogin(ctx context.Context, in *dto.UserWechatLoginIn) (out *dto.UserWechatLoginOut, err error) {
	loginResult, err := mini_program.Login(ctx, &mini_program.LoginParam{
		Code:          in.Code,
		EncryptedData: in.EncryptedData,
		IV:            in.IV,
	})
	if err != nil {
		return
	}
	if loginResult.PhoneNumber == "" {
		err = errcode.New(errcode.ErrValidationFailed, "未获取到手机号码")
		return
	}

	userInfoOut, err := service.User().InfoByPhoneNumberOrNil(ctx, &dto.UserInfoByPhoneNumberIn{
		PhoneNumber: loginResult.PhoneNumber,
	})
	if err != nil {
		return
	}

	token := ""
	expires := time.Time{}
	sessionKey := guid.S()

	if err = model.Transaction[po.User](ctx, dao.User, func(ctx context.Context, _ gdb.TX) (err error) {
		now := gtime.Now()
		userID := ""

		if userInfoOut == nil {
			userID = util.Unique(now)

			if _, err = model.Insert[po.User](ctx, dao.User, &do.User{
				UserId:       userID,
				PhoneNumber:  loginResult.PhoneNumber,
				Name:         "代驾用户" + gstr.SubStr(loginResult.PhoneNumber, -4),
				Status:       constant.UserStatusNormal,
				CreateReason: "小程序登录",
				CreatedAt:    now,
			}, model.WithInvalidateUK(gdb.Map{
				dao.User.UserId: userID,
			}), model.WithInvalidateUK(gdb.Map{
				dao.User.PhoneNumber: loginResult.PhoneNumber,
			}), model.WithDuplicate(gdb.Map{
				dao.User.UserId: gdb.Raw(dao.User.UserId),
			})); err != nil {
				return
			}

			entity, modErr := model.FindOne[po.User](ctx, dao.User, model.WithUK(gdb.Map{
				dao.User.PhoneNumber: loginResult.PhoneNumber,
			}))
			if modErr != nil {
				err = modErr
				return
			}

			userID = entity.UserId
		} else {
			userID = userInfoOut.UserID
		}

		tokenID := uuid.NewV7().String()

		token, expires, err = jwt.Generate(&jwt.Payload{
			IdentityID:   userID,
			IdentityType: constant.IdentityTypeUser,
			TokenID:      tokenID,
			SessionKey:   sessionKey,
		})
		if err != nil {
			return
		}

		if err = model.UpdateOneOrFail[po.User](ctx, dao.User, &do.User{
			TokenId:    tokenID,
			SessionKey: sessionKey,
		}, model.WithUK(gdb.Map{
			dao.User.UserId: userID,
		}), model.WithInvalidateUK(gdb.Map{
			dao.User.PhoneNumber: loginResult.PhoneNumber,
		})); err != nil {
			return
		}

		if userInfoOut == nil {
			if _, err = model.Insert[po.UserAccount](ctx, dao.UserAccount, &do.UserAccount{
				UserId:    userID,
				CreatedAt: now,
			}, model.WithInvalidateUK(gdb.Map{
				dao.UserAccount.UserId: userID,
			}), model.WithDuplicate(gdb.Map{
				dao.UserAccount.UserId: gdb.Raw(dao.UserAccount.UserId),
			})); err != nil {
				return
			}

			if _, err = model.Insert[po.UserOrderCurrent](ctx, dao.UserOrderCurrent, &do.UserOrderCurrent{
				UserId:    userID,
				CreatedAt: now,
			}, model.WithInvalidateUK(gdb.Map{
				dao.UserOrderCurrent.UserId: userID,
			}), model.WithDuplicate(gdb.Map{
				dao.UserOrderCurrent.UserId: gdb.Raw(dao.UserOrderCurrent.UserId),
			})); err != nil {
				return
			}

			if _, err = model.Insert[po.UserSetting](ctx, dao.UserSetting, &do.UserSetting{
				UserId:         userID,
				FriendHelpCall: true,
				CreatedAt:      now,
			}, model.WithInvalidateUK(gdb.Map{
				dao.UserSetting.UserId: userID,
			}), model.WithDuplicate(gdb.Map{
				dao.UserSetting.UserId: gdb.Raw(dao.UserSetting.UserId),
			})); err != nil {
				return
			}
		}

		_, err = model.Insert[po.UserWechat](ctx, dao.UserWechat, &do.UserWechat{
			UserId:    userID,
			Openid:    loginResult.OpenID,
			CreatedAt: now,
		}, model.WithInvalidateUK(gdb.Map{
			dao.UserWechat.UserId: userID,
		}), model.WithDuplicate(gdb.Map{
			dao.UserWechat.Openid:    dao.UserWechat.Openid,
			dao.UserWechat.UpdatedAt: dao.UserWechat.UpdatedAt,
		}))
		return
	}); err != nil {
		if errcode.Is(err, errcode.ErrOperationFailed) {
			err = errcode.New(err, "登录失败")
		}
		return
	}

	return &dto.UserWechatLoginOut{
		Token:      token,
		Expires:    expires,
		SessionKey: sessionKey,
	}, nil
}
