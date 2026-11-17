package user

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/util/gconv"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service/dto"
)

// SettingInfo 用户设置信息
//
// 参数:
//   - ctx: 上下文
//   - in.UserID: 用户编号
//
// 返回:
//   - out.FriendHelpCall: 朋友帮我叫代驾；true=开启，false=关闭
//   - out.TravelRecording: 行程录音；true=开启，false=关闭
//   - out.TravelSharing: 行程共享；true=开启，false=关闭
//   - out.CreatedAt: 创建时间
//   - out.UpdatedAt: 更新时间
//   - out.Version: 乐观锁版本号
//   - err: 错误
func (u *User) SettingInfo(ctx context.Context, in *dto.UserSettingInfoIn) (out *dto.UserSettingInfoOut, err error) {
	userSettingEntity, err := model.FindOne[po.UserSetting](ctx, dao.UserSetting, model.WithUK(gdb.Map{
		dao.UserSetting.UserId: in.UserID,
	}))
	if err != nil {
		return
	}
	if userSettingEntity == nil {
		out = &dto.UserSettingInfoOut{}
		return
	}

	return &dto.UserSettingInfoOut{
		FriendHelpCall:  gconv.Bool(userSettingEntity.FriendHelpCall),
		TravelRecording: gconv.Bool(userSettingEntity.TravelRecording),
		TravelSharing:   gconv.Bool(userSettingEntity.TravelSharing),
		CreatedAt:       userSettingEntity.CreatedAt,
		UpdatedAt:       userSettingEntity.UpdatedAt,
		Version:         userSettingEntity.Version,
	}, nil
}
