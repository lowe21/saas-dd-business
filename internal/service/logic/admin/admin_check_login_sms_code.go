package admin

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/gtime"

	"github.com/lowe21/lxv/pkg/errcode"
	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/do"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// CheckLoginSMSCode 校验登录短信验证码
//
// 参数:
//   - ctx: 上下文
//   - in.AdminID: 管理员编号
//   - in.SMSCode: 短信验证码
//
// 返回:
//   - out: 无
//   - err: 错误
func (a *Admin) CheckLoginSMSCode(ctx context.Context, in *dto.AdminCheckLoginSMSCodeIn) (out *dto.AdminCheckLoginSMSCodeOut, err error) {
	now := gtime.Now()

	adminCheckLoginLockOut, err := service.Admin().CheckLoginLock(ctx, &dto.AdminCheckLoginLockIn{
		AdminID: in.AdminID,
		Now:     now,
	})
	if err != nil {
		return
	}

	adminSMSInfoOut, err := service.Admin().SMSInfoOrNil(ctx, &dto.AdminSMSInfoIn{
		AdminID: in.AdminID,
	})
	if err != nil {
		return
	}
	if adminSMSInfoOut == nil || adminSMSInfoOut.SMSCode == "" {
		err = errcode.New(errcode.ErrValidationFailed, "请先获取短信验证码")
		return
	}
	if !adminSMSInfoOut.ExpiredAt.After(now) {
		err = errcode.New(errcode.ErrValidationFailed, "短信验证码已失效，请重新获取")
		return
	}
	if adminSMSInfoOut.SMSCode != in.SMSCode {
		failedCount := adminCheckLoginLockOut.FailedCount + 1
		lockedAt := adminCheckLoginLockOut.LockedAt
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
			dao.AdminVerify.Version: adminCheckLoginLockOut.Version,
		})); err != nil {
			return
		}

		err = errcode.New(errcode.ErrValidationFailed, "短信验证码错误")
		return
	}

	if adminCheckLoginLockOut.FailedCount > 0 {
		if err = model.UpdateOneOrFail[po.AdminVerify](ctx, dao.AdminVerify, &do.AdminVerify{
			FailedCount: 0,
			LockedAt:    gtime.New(),
			Version:     model.Increment(dao.AdminVerify.Version, 1),
		}, model.WithUK(gdb.Map{
			dao.AdminVerify.AdminId: in.AdminID,
		}), model.WithCondition(gdb.Map{
			dao.AdminVerify.Version: adminCheckLoginLockOut.Version,
		})); err != nil {
			return
		}
	}

	return &dto.AdminCheckLoginSMSCodeOut{}, nil
}
