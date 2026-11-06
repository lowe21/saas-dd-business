package order

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"

	"github.com/lowe21/lxv/pkg/errcode"
	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// PrepareCreate 准备下单
//
// 参数:
//   - ctx: 上下文
//   - in.Now: 当前时间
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
//
// 返回:
//   - out.UserID: 用户编号
//   - out.OrdererPhoneNumber: 下单人手机号码
//   - out.OrdererName: 下单人名称
//   - out.PassengerPhoneNumber: 乘车人手机号码
//   - out.PassengerName: 乘车人名称
//   - out.PaymentType: 支付类型；ORDERER=下单人支付，PASSENGER=乘车人支付
//   - err: 错误
func (o *Order) PrepareCreate(ctx context.Context, in *dto.OrderPrepareCreateIn) (out *dto.OrderPrepareCreateOut, err error) {
	userInfoOut, err := service.User().Info(ctx, &dto.UserInfoIn{
		UserID: in.UserID,
	})
	if err != nil {
		return
	}

	if in.EstimateID != "" {
		billingEstimateEntity, modErr := model.FindOne[po.BillingEstimate](ctx, dao.BillingEstimate, model.WithUK(gdb.Map{
			dao.BillingEstimate.EstimateId: in.EstimateID,
		}))
		if modErr != nil {
			err = modErr
			return
		}
		if billingEstimateEntity == nil || in.Now.Sub(billingEstimateEntity.CreatedAt) >= constant.BillingEstimateTTL {
			err = errcode.New(errcode.ErrValidationFailed, "预估不存在或已过期，请刷新后重新下单")
			return
		}
		if fmt.Sprintf("%.6f,%.6f", billingEstimateEntity.OriginLongitude, billingEstimateEntity.OriginLatitude) != fmt.Sprintf("%.6f,%.6f", in.OriginLongitude, in.OriginLatitude) {
			err = errcode.New(errcode.ErrValidationFailed, "预估出发地与下单出发地不一致")
			return
		}
		if fmt.Sprintf("%.6f,%.6f", billingEstimateEntity.DestinationLongitude, billingEstimateEntity.DestinationLatitude) != fmt.Sprintf("%.6f,%.6f", in.DestinationLongitude, in.DestinationLatitude) {
			err = errcode.New(errcode.ErrValidationFailed, "预估目的地与下单目的地不一致")
			return
		}
	}

	userID := in.UserID
	ordererPhoneNumber := userInfoOut.PhoneNumber
	ordererName := userInfoOut.Name
	passengerPhoneNumber := userInfoOut.PhoneNumber
	passengerName := userInfoOut.Name
	paymentType := constant.PaymentTypeOrderer

	if in.OrderType == constant.OrderTypeFriend {
		if userInfoOut.PhoneNumber == in.PassengerPhoneNumber {
			err = errcode.New(errcode.ErrValidationFailed, "乘车人手机号码不能与下单人相同")
			return
		}

		userOrderFriendEntity, modErr := model.FindOne[po.UserOrderFriend](ctx, dao.UserOrderFriend, model.WithUK(gdb.Map{
			dao.UserOrderFriend.UserId: in.UserID,
			dao.UserOrderFriend.Date:   in.Now.Format("Y-m-d"),
		}))
		if modErr != nil {
			err = modErr
			return
		}
		if userOrderFriendEntity != nil && userOrderFriendEntity.OrderCount >= constant.UserDailyFriendOrderCreateLimit {
			err = errcode.New(errcode.ErrValidationFailed, "今日帮朋友叫单次数已达上限")
			return
		}

		userAddOrGetUserIDOut, svcErr := service.User().AddOrGetUserID(ctx, &dto.UserAddOrGetUserIDIn{
			PhoneNumber:  in.PassengerPhoneNumber,
			Name:         "代驾用户" + gstr.SubStr(in.PassengerPhoneNumber, -4),
			CreateReason: "帮朋友叫",
		})
		if svcErr != nil {
			err = svcErr
			return
		}

		userInfoOut, err = service.User().Info(ctx, &dto.UserInfoIn{
			UserID: userAddOrGetUserIDOut.UserID,
		})
		if err != nil {
			return
		}
		if userInfoOut.Status == constant.UserStatusDisabled {
			err = errcode.New(errcode.ErrValidationFailed, "该用户已禁用")
			return
		}

		userSettingEntity, modErr := model.FindOne[po.UserSetting](ctx, dao.UserSetting, model.WithUK(gdb.Map{
			dao.UserSetting.UserId: userAddOrGetUserIDOut.UserID,
		}))
		if modErr != nil {
			err = modErr
			return
		}
		if userSettingEntity != nil && !gconv.Bool(userSettingEntity.FriendHelpCall) {
			err = errcode.New(errcode.ErrValidationFailed, "该用户不允许朋友帮叫代驾")
			return
		}

		if in.PaymentType == constant.PaymentTypePassenger {
			userID = userAddOrGetUserIDOut.UserID
		}
		passengerPhoneNumber = userInfoOut.PhoneNumber
		passengerName = userInfoOut.Name
		paymentType = in.PaymentType
	}

	userOrderEntity, err := model.FindOne[po.UserOrder](ctx, dao.UserOrder, model.WithUK(gdb.Map{
		dao.UserOrder.UserId: userID,
	}))
	if err != nil {
		return
	}
	if userOrderEntity != nil && userOrderEntity.OrderId != "" {
		if paymentType == constant.PaymentTypeOrderer {
			err = errcode.New(errcode.ErrValidationFailed, "存在进行中或未支付订单")
		} else {
			err = errcode.New(errcode.ErrValidationFailed, "该用户存在进行中或未支付订单")
		}
		return
	}

	userOrderCancelEntity, err := model.FindOne[po.UserOrderCancel](ctx, dao.UserOrderCancel, model.WithUK(gdb.Map{
		dao.UserOrderCancel.UserId: userID,
		dao.UserOrderCancel.Date:   in.Now.Format("Y-m-d"),
	}))
	if err != nil {
		return
	}
	if userOrderCancelEntity != nil && userOrderCancelEntity.CancelCount >= constant.UserDailyOrderCancelLimit {
		if paymentType == constant.PaymentTypeOrderer {
			err = errcode.New(errcode.ErrValidationFailed, "今日取消订单次数过多，已限制下单")
		} else {
			err = errcode.New(errcode.ErrValidationFailed, "该用户今日取消订单次数过多，已限制下单")
		}
		return
	}

	return &dto.OrderPrepareCreateOut{
		UserID:               userID,
		OrdererPhoneNumber:   ordererPhoneNumber,
		OrdererName:          ordererName,
		PassengerPhoneNumber: passengerPhoneNumber,
		PassengerName:        passengerName,
		PaymentType:          paymentType,
	}, nil
}
