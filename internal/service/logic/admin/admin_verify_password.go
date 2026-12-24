package admin

import (
	"context"
	"errors"
	"fmt"
	"math"

	"golang.org/x/crypto/bcrypt"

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

// VerifyPassword 校验密码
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
func (a *Admin) VerifyPassword(ctx context.Context, in *dto.AdminVerifyPasswordIn) (out *dto.AdminVerifyPasswordOut, err error) {
	if in.HashedPassword == "" {
		err = errcode.New(errcode.ErrValidationFailed, "账号未设置密码，请使用短信登录")
		return
	}

	now := gtime.Now()

	entity, err := model.FindOne[po.AdminVerify](ctx, dao.AdminVerify, model.WithUK(gdb.Map{
		dao.AdminVerify.AdminId: in.AdminID,
	}))
	if err != nil {
		return
	}
	if !entity.LockedAt.IsZero() {
		unlockAt := entity.LockedAt.Add(constant.AdminLoginLockTTL)
		if unlockAt.After(now) {
			err = errcode.New(errcode.ErrValidationFailed, fmt.Sprintf("尝试次数过多，请在%.f分钟后再试", math.Ceil(unlockAt.Sub(now).Minutes())))
			return
		}
	}

	if err = bcrypt.CompareHashAndPassword([]byte(in.HashedPassword), []byte(in.Password)); err != nil {
		if !errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return
		}

		failedCount := entity.FailedCount + 1
		lockedAt := entity.LockedAt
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
			dao.AdminVerify.Version: entity.Version,
		})); err != nil {
			return
		}

		err = errcode.New(errcode.ErrValidationFailed, "密码错误")
		return
	}

	if entity.FailedCount > 0 {
		if err = model.UpdateOneOrFail[po.AdminVerify](ctx, dao.AdminVerify, &do.AdminVerify{
			FailedCount: 0,
			LockedAt:    gtime.New(),
			Version:     model.Increment(dao.AdminVerify.Version, 1),
		}, model.WithUK(gdb.Map{
			dao.AdminVerify.AdminId: in.AdminID,
		}), model.WithCondition(gdb.Map{
			dao.AdminVerify.Version: entity.Version,
		})); err != nil {
			return
		}
	}

	return &dto.AdminVerifyPasswordOut{}, nil
}
