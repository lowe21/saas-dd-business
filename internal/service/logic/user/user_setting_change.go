package user

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"

	"github.com/lowe21/lxv/pkg/errcode"
	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/do"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service/dto"
)

// SettingChange 用户设置变更
//
// 参数:
//   - ctx: 上下文
//   - in.UserID: 用户编号
//   - in.Item: 设置项
//   - in.Value: 设置值
//
// 返回:
//   - out: 无
//   - err: 错误
func (u *User) SettingChange(ctx context.Context, in *dto.UserSettingChangeIn) (out *dto.UserSettingChangeOut, err error) {
	data := &do.UserSetting{}

	switch in.Item {
	case constant.UserSettingItemFriendHelpCall, constant.UserSettingItemTravelRecording, constant.UserSettingItemTravelSharing:
		if err = g.Validator().Rules("boolean").Data(in.Value).Run(ctx); err != nil {
			return
		}

		switch in.Item {
		case constant.UserSettingItemFriendHelpCall:
			data.FriendHelpCall = gconv.Bool(in.Value)
		case constant.UserSettingItemTravelRecording:
			data.TravelRecording = gconv.Bool(in.Value)
		case constant.UserSettingItemTravelSharing:
			data.TravelSharing = gconv.Bool(in.Value)
		}
	default:
		err = errcode.New(errcode.ErrValidationFailed, "未知设置项")
		return
	}

	if _, err = model.UpdateOne[po.UserSetting](ctx, dao.UserSetting, data, model.WithUK(gdb.Map{
		dao.UserSetting.UserId: in.UserID,
	})); err != nil {
		return
	}

	return &dto.UserSettingChangeOut{}, nil
}
