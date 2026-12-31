package driver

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
	"saas-dd-business/internal/sdk/wechat/driver/mini_program"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
	"saas-dd-business/util"
)

// WechatLogin 司机微信登录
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
func (d *Driver) WechatLogin(ctx context.Context, in *dto.DriverWechatLoginIn) (out *dto.DriverWechatLoginOut, err error) {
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

	driverInfoOut, err := service.Driver().InfoByPhoneNumberOrNil(ctx, &dto.DriverInfoByPhoneNumberIn{
		PhoneNumber: loginResult.PhoneNumber,
	})
	if err != nil {
		return
	}

	token := ""
	expires := time.Time{}
	sessionKey := guid.S()

	if err = model.Transaction[po.Driver](ctx, dao.Driver, func(ctx context.Context, _ gdb.TX) (err error) {
		now := gtime.Now()
		driverID := ""

		if driverInfoOut == nil {
			driverID = util.Unique(now)

			if _, err = model.Insert[po.Driver](ctx, dao.Driver, &do.Driver{
				DriverId:    driverID,
				PhoneNumber: loginResult.PhoneNumber,
				Name:        "代驾司机" + gstr.SubStr(loginResult.PhoneNumber, -4),
				Status:      constant.DriverStatusUnjoined,
				CreatedAt:   now,
			}, model.WithInvalidateUK(gdb.Map{
				dao.Driver.DriverId: driverID,
			}), model.WithInvalidateUK(gdb.Map{
				dao.Driver.PhoneNumber: loginResult.PhoneNumber,
			}), model.WithDuplicate(gdb.Map{
				dao.Driver.DriverId: gdb.Raw(dao.Driver.DriverId),
			})); err != nil {
				return
			}

			entity, modErr := model.FindOne[po.Driver](ctx, dao.Driver, model.WithUK(gdb.Map{
				dao.Driver.PhoneNumber: loginResult.PhoneNumber,
			}))
			if modErr != nil {
				err = modErr
				return
			}

			driverID = entity.DriverId
		} else {
			driverID = driverInfoOut.DriverID
		}

		tokenID := uuid.NewV7().String()

		token, expires, err = jwt.Generate(&jwt.Payload{
			IdentityID:   driverID,
			IdentityType: constant.IdentityTypeDriver,
			TokenID:      tokenID,
			SessionKey:   sessionKey,
		})
		if err != nil {
			return
		}

		if err = model.UpdateOneOrFail[po.Driver](ctx, dao.Driver, &do.Driver{
			TokenId:    tokenID,
			SessionKey: sessionKey,
		}, model.WithUK(gdb.Map{
			dao.Driver.DriverId: driverID,
		}), model.WithInvalidateUK(gdb.Map{
			dao.Driver.PhoneNumber: loginResult.PhoneNumber,
		})); err != nil {
			return
		}

		if driverInfoOut == nil {
			if _, err = model.Insert[po.DriverAccount](ctx, dao.DriverAccount, &do.DriverAccount{
				DriverId:  driverID,
				CreatedAt: now,
			}, model.WithInvalidateUK(gdb.Map{
				dao.DriverAccount.DriverId: driverID,
			}), model.WithDuplicate(gdb.Map{
				dao.DriverAccount.DriverId: gdb.Raw(dao.DriverAccount.DriverId),
			})); err != nil {
				return
			}

			if _, err = model.Insert[po.DriverWork](ctx, dao.DriverWork, &do.DriverWork{
				DriverId:  driverID,
				Status:    constant.DriverWorkStatusIdle,
				CreatedAt: now,
			}, model.WithInvalidateUK(gdb.Map{
				dao.DriverWork.DriverId: driverID,
			}), model.WithDuplicate(gdb.Map{
				dao.DriverWork.DriverId: gdb.Raw(dao.DriverWork.DriverId),
			})); err != nil {
				return
			}
		}

		_, err = model.Insert[po.DriverWechat](ctx, dao.DriverWechat, &do.DriverWechat{
			DriverId:  driverID,
			Openid:    loginResult.OpenID,
			CreatedAt: now,
		}, model.WithInvalidateUK(gdb.Map{
			dao.DriverWechat.DriverId: driverID,
		}), model.WithDuplicate(gdb.Map{
			dao.DriverWechat.Openid:    dao.DriverWechat.Openid,
			dao.DriverWechat.UpdatedAt: dao.DriverWechat.UpdatedAt,
		}))
		return
	}); err != nil {
		if errcode.Is(err, errcode.ErrOperationFailed) {
			err = errcode.New(err, "登录失败")
		}
		return
	}

	return &dto.DriverWechatLoginOut{
		Token:      token,
		Expires:    expires,
		SessionKey: sessionKey,
	}, nil
}
