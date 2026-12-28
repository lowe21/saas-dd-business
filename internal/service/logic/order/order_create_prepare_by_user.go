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

// CreatePrepareByUser 用户下单准备
//
// 参数:
//   - ctx: 上下文
//   - in.UserID: 用户编号
//   - in.OrderType: 订单类型；MYSELF=给自己叫，FRIEND=帮朋友叫
//   - in.PassengerPhoneNumber: 乘车人手机号码
//   - in.OriginAddress: 出发地
//   - in.OriginLongitude: 出发地经度
//   - in.OriginLatitude: 出发地纬度
//   - in.DestinationAddress: 目的地
//   - in.DestinationLongitude: 目的地经度
//   - in.DestinationLatitude: 目的地纬度
//   - in.EstimateID: 预估编号
//   - in.PaymentType: 支付类型；ORDERER=下单人支付，PASSENGER=乘车人支付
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
//   - out.PaymentType: 支付类型；ORDERER=下单人支付，PASSENGER=乘车人支付
//   - err: 错误
func (o *Order) CreatePrepareByUser(ctx context.Context, in *dto.OrderCreatePrepareByUserIn) (out *dto.OrderCreatePrepareByUserOut, err error) {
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

	userInfoOut, err := service.User().Info(ctx, &dto.UserInfoIn{
		UserID: in.UserID,
	})
	if err != nil {
		return
	}
	if userInfoOut.Status != constant.UserStatusNormal {
		switch userInfoOut.Status {
		case constant.UserStatusDisabled:
			err = errcode.New(errcode.ErrValidationFailed, "账号已禁用")
		default:
			err = errcode.New(errcode.ErrValidationFailed, "账号状态无效")
		}
		return
	}

	userID := in.UserID
	ordererID := userID
	ordererPhoneNumber := userInfoOut.PhoneNumber
	ordererName := userInfoOut.Name
	passengerID := ordererID
	passengerPhoneNumber := ordererPhoneNumber
	passengerName := ordererName
	paymentType := constant.PaymentTypeOrderer

	if in.OrderType == constant.OrderTypeFriend {
		if userInfoOut.PhoneNumber == in.PassengerPhoneNumber {
			err = errcode.New(errcode.ErrValidationFailed, "乘车人手机号码不能与下单人相同")
			return
		}

		userOrderFriendOut, svcErr := service.User().OrderFriend(ctx, &dto.UserOrderFriendIn{
			UserID: userID,
			Date:   in.Now.Format("Y-m-d"),
		})
		if svcErr != nil {
			err = svcErr
			return
		}
		if userOrderFriendOut.OrderCountLeft <= 0 {
			err = errcode.New(errcode.ErrValidationFailed, "今日帮朋友叫单次数已达上限")
			return
		}

		userAddOut, svcErr := service.User().AddOrGetUserID(ctx, &dto.UserAddOrGetUserIDIn{
			PhoneNumber:  in.PassengerPhoneNumber,
			Name:         "代驾用户" + gstr.SubStr(in.PassengerPhoneNumber, -4),
			CreateReason: "帮朋友叫",
		})
		if svcErr != nil {
			err = svcErr
			return
		}

		userInfoOut, svcErr = service.User().Info(ctx, &dto.UserInfoIn{
			UserID: userAddOut.UserID,
		})
		if svcErr != nil {
			err = svcErr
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

		userSettingInfoOut, svcErr := service.User().SettingInfo(ctx, &dto.UserSettingInfoIn{
			UserID: userAddOut.UserID,
		})
		if svcErr != nil {
			err = svcErr
			return
		}
		if !userSettingInfoOut.FriendHelpCall {
			err = errcode.New(errcode.ErrValidationFailed, "该用户不允许朋友帮叫代驾")
			return
		}

		if in.PaymentType == constant.PaymentTypePassenger {
			userID = userAddOut.UserID
		}
		passengerID = userAddOut.UserID
		passengerPhoneNumber = userInfoOut.PhoneNumber
		passengerName = userInfoOut.Name
		paymentType = in.PaymentType
	}

	userOrderCurrentOut, err := service.User().OrderCurrent(ctx, &dto.UserOrderCurrentIn{
		UserID: userID,
	})
	if err != nil {
		return
	}
	if userOrderCurrentOut.OrderID != "" {
		if paymentType == constant.PaymentTypeOrderer {
			err = errcode.New(errcode.ErrValidationFailed, "存在进行中或未支付订单")
		} else {
			err = errcode.New(errcode.ErrValidationFailed, "该用户存在进行中或未支付订单")
		}
		return
	}

	userOrderCancelOut, err := service.User().OrderCancel(ctx, &dto.UserOrderCancelIn{
		UserID: userID,
		Date:   in.Now.Format("Y-m-d"),
	})
	if err != nil {
		return
	}
	if userOrderCancelOut.CancelCountLeft <= 0 {
		if paymentType == constant.PaymentTypeOrderer {
			err = errcode.New(errcode.ErrValidationFailed, "今日取消订单次数过多，已限制下单")
		} else {
			err = errcode.New(errcode.ErrValidationFailed, "该用户今日取消订单次数过多，已限制下单")
		}
		return
	}

	return &dto.OrderCreatePrepareByUserOut{
		UserID:               userID,
		OrdererID:            ordererID,
		OrdererPhoneNumber:   ordererPhoneNumber,
		OrdererName:          ordererName,
		PassengerID:          passengerID,
		PassengerPhoneNumber: passengerPhoneNumber,
		PassengerName:        passengerName,
		PaymentType:          paymentType,
	}, nil
}
