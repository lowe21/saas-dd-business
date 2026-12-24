package admin

import (
	"context"
	"fmt"
	"math"

	"github.com/gogf/gf/v2/database/gdb"

	"github.com/lowe21/lxv/pkg/errcode"
	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service/dto"
)

// CheckLoginLock 检查登录锁定
//
// 参数:
//   - ctx: 上下文
//   - in.AdminID: 管理员编号
//   - in.Now: 当前时间
//
// 返回:
//   - out.FailedCount: 失败次数
//   - out.LockedAt: 锁定时间
//   - out.Version: 版本
//   - err: 错误
func (a *Admin) CheckLoginLock(ctx context.Context, in *dto.AdminCheckLoginLockIn) (out *dto.AdminCheckLoginLockOut, err error) {
	entity, err := model.FindOne[po.AdminVerify](ctx, dao.AdminVerify, model.WithUK(gdb.Map{
		dao.AdminVerify.AdminId: in.AdminID,
	}))
	if err != nil {
		return
	}
	if entity == nil {
		err = errcode.New(errcode.ErrValidationFailed, "账号异常")
		return
	}
	if !entity.LockedAt.IsZero() {
		unlockAt := entity.LockedAt.Add(constant.AdminLoginLockTTL)
		if unlockAt.After(in.Now) {
			err = errcode.New(errcode.ErrValidationFailed, fmt.Sprintf("尝试次数过多，请在%.f分钟后再试", math.Ceil(unlockAt.Sub(in.Now).Minutes())))
			return
		}
	}

	return &dto.AdminCheckLoginLockOut{
		FailedCount: entity.FailedCount,
		LockedAt:    entity.LockedAt,
		Version:     entity.Version,
	}, nil
}
