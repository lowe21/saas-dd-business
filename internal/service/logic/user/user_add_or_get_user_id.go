package user

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/gtime"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/do"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
	"saas-dd-business/util"
)

// AddOrGetUserID 添加用户，存在则返回用户编号
//
// 参数:
//   - ctx: 上下文
//   - in.PhoneNumber: 手机号码
//   - in.Name: 名称
//   - in.CreateReason: 创建原因
//
// 返回:
//   - out.UserID: 用户编号
//   - err: 错误
func (u *User) AddOrGetUserID(ctx context.Context, in *dto.UserAddOrGetUserIDIn) (out *dto.UserAddOrGetUserIDOut, err error) {
	userInfoOut, err := service.User().InfoByPhoneNumberOrNil(ctx, &dto.UserInfoByPhoneNumberIn{
		PhoneNumber: in.PhoneNumber,
	})
	if err != nil {
		return
	}
	if userInfoOut != nil {
		out = &dto.UserAddOrGetUserIDOut{
			UserID: userInfoOut.UserID,
		}
		return
	}

	now := gtime.Now()
	userID := util.Unique(now)

	if err = model.Transaction[po.User](ctx, dao.User, func(ctx context.Context, _ gdb.TX) (err error) {
		if _, err = model.Insert[po.User](ctx, dao.User, &do.User{
			UserId:       userID,
			PhoneNumber:  in.PhoneNumber,
			Name:         in.Name,
			Status:       constant.UserStatusNormal,
			CreateReason: in.CreateReason,
			CreatedAt:    now,
		}, model.WithInvalidateUK(gdb.Map{
			dao.User.UserId: userID,
		}), model.WithInvalidateUK(gdb.Map{
			dao.User.PhoneNumber: in.PhoneNumber,
		}), model.WithDuplicate(gdb.Map{
			dao.User.UserId: gdb.Raw(dao.User.UserId),
		})); err != nil {
			return
		}

		userEntity, err := model.FindOne[po.User](ctx, dao.User, model.WithUK(gdb.Map{
			dao.User.PhoneNumber: in.PhoneNumber,
		}), model.WithForUpdate())
		if err != nil {
			return
		}
		userID = userEntity.UserId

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

		_, err = model.Insert[po.UserSetting](ctx, dao.UserSetting, &do.UserSetting{
			UserId:         userID,
			FriendHelpCall: true,
			CreatedAt:      now,
		}, model.WithInvalidateUK(gdb.Map{
			dao.UserSetting.UserId: userID,
		}), model.WithDuplicate(gdb.Map{
			dao.UserSetting.UserId: gdb.Raw(dao.UserSetting.UserId),
		}))
		return
	}); err != nil {
		return
	}

	return &dto.UserAddOrGetUserIDOut{
		UserID: userID,
	}, nil
}
