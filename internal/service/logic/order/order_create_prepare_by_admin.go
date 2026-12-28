package order

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/text/gstr"

	"github.com/lowe21/lxv/pkg/errcode"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// CreatePrepareByAdmin 管理员下单准备
//
// 参数:
//   - ctx: 上下文
//   - in.Admin: 管理员编号
//   - in.UserPhoneNumber: 用户手机号码
//   - in.OriginAddress: 出发地
//   - in.OriginLongitude: 出发地经度
//   - in.OriginLatitude: 出发地纬度
//   - in.DestinationAddress: 目的地
//   - in.DestinationLongitude: 目的地经度
//   - in.DestinationLatitude: 目的地纬度
//   - in.EstimateID: 预估编号
//   - in.Now: 当前时间
//
// 返回:
//   - out.UserID: 用户编号
//   - out.OrdererID: 下单人编号
//   - out.OrdererPhoneNumber: 下单人手机号码
//   - out.OrdererName: 下单人名称
//   - out.PassengerID: 乘车人编号
//   - out.PassengerPhoneNumber: 乘车人手机号码
//   - out.PassengerName: 乘车人名称
//   - err: 错误
func (o *Order) CreatePrepareByAdmin(ctx context.Context, in *dto.OrderCreatePrepareByAdminIn) (out *dto.OrderCreatePrepareByAdminOut, err error) {
	if in.EstimateID != "" {
		orderEstimateInfoOut, svcErr := service.Order().EstimateInfoOrNil(ctx, &dto.OrderEstimateInfoIn{
			EstimateID: in.EstimateID,
		})
		if svcErr != nil {
			err = svcErr
			return
		}
		if orderEstimateInfoOut == nil || in.Now.Sub(orderEstimateInfoOut.CreatedAt) >= constant.OrderEstimateTTL {
			err = errcode.New(errcode.ErrNotFound, "预估不存在或已过期")
			return
		}
		if fmt.Sprintf(constant.OrderEstimatePointFormat, orderEstimateInfoOut.OriginLongitude, orderEstimateInfoOut.OriginLatitude) != fmt.Sprintf(constant.OrderEstimatePointFormat, in.OriginLongitude, in.OriginLatitude) {
			err = errcode.New(errcode.ErrValidationFailed, "预估出发地与下单出发地不一致")
			return
		}
		if fmt.Sprintf(constant.OrderEstimatePointFormat, orderEstimateInfoOut.DestinationLongitude, orderEstimateInfoOut.DestinationLatitude) != fmt.Sprintf(constant.OrderEstimatePointFormat, in.DestinationLongitude, in.DestinationLatitude) {
			err = errcode.New(errcode.ErrValidationFailed, "预估目的地与下单目的地不一致")
			return
		}
	}

	adminInfoOut, err := service.Admin().Info(ctx, &dto.AdminInfoIn{
		AdminID: in.AdminID,
	})
	if err != nil {
		return
	}
	if adminInfoOut.Status != constant.AdminStatusNormal {
		switch adminInfoOut.Status {
		case constant.AdminStatusDisabled:
			err = errcode.New(errcode.ErrValidationFailed, "账号已禁用")
		default:
			err = errcode.New(errcode.ErrValidationFailed, "账号状态无效")
		}
		return
	}

	userAddOut, err := service.User().AddOrGetUserID(ctx, &dto.UserAddOrGetUserIDIn{
		PhoneNumber:  in.UserPhoneNumber,
		Name:         "代驾用户" + gstr.SubStr(in.UserPhoneNumber, -4),
		CreateReason: "后台下单",
	})
	if err != nil {
		return
	}

	userInfoOut, err := service.User().Info(ctx, &dto.UserInfoIn{
		UserID: userAddOut.UserID,
	})
	if err != nil {
		return
	}
	if userInfoOut.Status != constant.UserStatusNormal {
		switch userInfoOut.Status {
		case constant.UserStatusDisabled:
			err = errcode.New(errcode.ErrValidationFailed, "该用户已禁用")
		default:
			err = errcode.New(errcode.ErrValidationFailed, "该用户状态无效")
		}
		return
	}

	userOrderCurrentOut, err := service.User().OrderCurrent(ctx, &dto.UserOrderCurrentIn{
		UserID: userAddOut.UserID,
	})
	if err != nil {
		return
	}
	if userOrderCurrentOut.OrderID != "" {
		err = errcode.New(errcode.ErrValidationFailed, "该用户存在进行中或未支付订单")
		return
	}

	userOrderCancelOut, err := service.User().OrderCancel(ctx, &dto.UserOrderCancelIn{
		UserID: userAddOut.UserID,
		Date:   in.Now.Format("Y-m-d"),
	})
	if err != nil {
		return
	}
	if userOrderCancelOut.CancelCountLeft <= 0 {
		err = errcode.New(errcode.ErrValidationFailed, "该用户今日取消订单次数过多，已限制下单")
		return
	}

	return &dto.OrderCreatePrepareByAdminOut{
		UserID:               userAddOut.UserID,
		OrdererID:            in.AdminID,
		OrdererPhoneNumber:   adminInfoOut.PhoneNumber,
		OrdererName:          adminInfoOut.Name,
		PassengerID:          userAddOut.UserID,
		PassengerPhoneNumber: userInfoOut.PhoneNumber,
		PassengerName:        userInfoOut.Name,
	}, nil
}
