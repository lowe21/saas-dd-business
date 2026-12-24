package admin

import (
	"context"
	"fmt"
	"math"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/gtime"

	"github.com/lowe21/lxv/pkg/errcode"
	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/do"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service/dto"
)

// VerifySMSCode 校验短信验证码
//
// 参数:
//   - ctx: 上下文
//   - in.AdminID: 管理员编号
//   - in.SMSCode: 短信验证码
//
// 返回:
//   - out: 无
//   - err: 错误
func (a *Admin) VerifySMSCode(ctx context.Context, in *dto.AdminVerifySMSCodeIn) (out *dto.AdminVerifySMSCodeOut, err error) {
	adminVerifyEntity, err := model.FindOne[po.AdminVerify](ctx, dao.AdminVerify, model.WithUK(gdb.Map{
		dao.AdminVerify.AdminId: in.AdminID,
	}))
	if err != nil {
		return
	}

	now := gtime.Now()
	if !adminVerifyEntity.LockedAt.IsZero() {
		unlockAt := adminVerifyEntity.LockedAt.Add(constant.AdminLoginLockTTL)
		if unlockAt.After(now) {
			err = errcode.New(errcode.ErrValidationFailed, fmt.Sprintf("尝试次数过多，请在%.f分钟后再试", math.Ceil(unlockAt.Sub(now).Minutes())))
			return
		}
	}

	adminSMSEntity, err := model.FindOne[po.AdminSms](ctx, dao.AdminSms, model.WithUK(gdb.Map{
		dao.AdminSms.AdminId: in.AdminID,
	}))
	if err != nil {
		return
	}
	if adminSMSEntity == nil || adminSMSEntity.SmsCode == "" {
		err = errcode.New(errcode.ErrValidationFailed, "请先获取短信验证码")
		return
	}
	if !adminSMSEntity.ExpiredAt.After(now) {
		err = errcode.New(errcode.ErrValidationFailed, "短信验证码已失效，请重新获取")
		return
	}
	if adminSMSEntity.SmsCode != in.SMSCode {
		failedCount := adminVerifyEntity.FailedCount + 1
		lockedAt := adminVerifyEntity.LockedAt
		if failedCount >= constant.AdminLoginFailMaxCount {
			failedCount = 0
			lockedAt = now
		}

		if err = model.UpdateOneOrFail[po.AdminVerify](ctx, dao.AdminVerify, &do.AdminVerify{
			FailedCount: failedCount,
			LockedAt:    lockedAt,
			Version:     model.Increment(dao.AdminVerify.Version, 1),
		}, model.WithUK(gdb.Map{
			dao.AdminVerify.AdminId: in.AdminID,
		}), model.WithCondition(gdb.Map{
			dao.AdminVerify.Version: adminVerifyEntity.Version,
		})); err != nil {
			return
		}

		err = errcode.New(errcode.ErrValidationFailed, "短信验证码错误")
		return
	}

	if adminVerifyEntity.FailedCount > 0 {
		if err = model.UpdateOneOrFail[po.AdminVerify](ctx, dao.AdminVerify, &do.AdminVerify{
			FailedCount: 0,
			LockedAt:    gtime.New(),
			Version:     model.Increment(dao.AdminVerify.Version, 1),
		}, model.WithUK(gdb.Map{
			dao.AdminVerify.AdminId: in.AdminID,
		}), model.WithCondition(gdb.Map{
			dao.AdminVerify.Version: adminVerifyEntity.Version,
		})); err != nil {
			return
		}
	}

	return &dto.AdminVerifySMSCodeOut{}, nil
}
