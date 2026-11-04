package user

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"

	"github.com/lowe21/lxv/pkg/errcode"
	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// CheckOrderCreate 检查用户下单
//
// 参数:
//   - ctx: 上下文
//   - in.UserID: 用户编号
//
// 返回:
//   - out.PhoneNumber: 手机号码
//   - out.Name: 名称
//   - err: 错误
func (u *User) CheckOrderCreate(ctx context.Context, in *dto.UserCheckOrderCreateIn) (out *dto.UserCheckOrderCreateOut, err error) {
	userInfoOut, err := service.User().Info(ctx, &dto.UserInfoIn{
		UserID: in.UserID,
	})
	if err != nil {
		return
	}
	if userInfoOut.Status == constant.UserStatusDisabled {
		err = errcode.New(errcode.ErrValidationFailed, "下单失败，用户已禁用")
		return
	}

	if in.OrderType == constant.OrderTypeFriend {
		userSettingEntity, modErr := model.FindOne[po.UserSetting](ctx, dao.UserSetting, model.WithUK(
			dao.UserSetting.UserId, in.UserID,
		))
		if modErr != nil {
			err = modErr
			return
		}
		if userSettingEntity != nil && !gconv.Bool(userSettingEntity.FriendHelpCall) {
			err = errcode.New(errcode.ErrValidationFailed, "下单失败，用户不允许朋友帮叫代驾")
			return
		}
	}

	userOrderEntity, err := model.FindOne[po.UserOrder](ctx, dao.UserOrder, model.WithUK(
		dao.UserOrder.UserId, in.UserID,
	))
	if err != nil {
		return
	}
	if userOrderEntity != nil && userOrderEntity.OrderId != "" {
		err = errcode.New(errcode.ErrValidationFailed, "下单失败，用户存在未完成的订单")
		return
	}

	userCancelEntity, err := model.FindOne[po.UserCancel](ctx, dao.UserCancel, model.WithUK(
		dao.UserCancel.UserId, in.UserID,
	), model.WithUK(
		dao.UserCancel.Date, gtime.Now().Format("Y-m-d"),
	))
	if err != nil {
		return
	}
	if userCancelEntity != nil && userCancelEntity.CancelCount >= constant.UserDailyOrderCancelLimit {
		err = errcode.New(errcode.ErrValidationFailed, fmt.Sprintf("下单失败，用户今日已取消订单%d次", constant.UserDailyOrderCancelLimit))
		return
	}

	return &dto.UserCheckOrderCreateOut{
		PhoneNumber: userInfoOut.PhoneNumber,
		Name:        userInfoOut.Name,
	}, nil
}
