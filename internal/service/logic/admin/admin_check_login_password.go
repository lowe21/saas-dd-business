package admin

import (
	"context"
	"errors"

	"golang.org/x/crypto/bcrypt"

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

// CheckLoginPassword 校验登录密码
//
// 参数:
//   - ctx: 上下文
//   - in.AdminID: 管理员编号
//   - in.Password: 密码
//   - in.HashedPassword: 哈希密码
//
// 返回:
//   - out: 无
//   - err: 错误
func (a *Admin) CheckLoginPassword(ctx context.Context, in *dto.AdminCheckLoginPasswordIn) (out *dto.AdminCheckLoginPasswordOut, err error) {
	if in.HashedPassword == "" {
		err = errcode.New(errcode.ErrValidationFailed, "账号未设置密码，请使用短信登录")
		return
	}

	now := gtime.Now()

	adminCheckLoginLockOut, err := service.Admin().CheckLoginLock(ctx, &dto.AdminCheckLoginLockIn{
		AdminID: in.AdminID,
		Now:     now,
	})
	if err != nil {
		return
	}

	if err = bcrypt.CompareHashAndPassword([]byte(in.HashedPassword), []byte(in.Password)); err != nil {
		if !errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return
		}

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

		err = errcode.New(errcode.ErrValidationFailed, "密码错误")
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

	return &dto.AdminCheckLoginPasswordOut{}, nil
}
