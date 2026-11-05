package order

import (
	"context"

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
	"saas-dd-business/util"
)

// CreateByUser 用户下单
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
//
// 返回:
//   - out.OrderID: 订单编号
//   - err: 错误
func (o *Order) CreateByUser(ctx context.Context, in *dto.OrderCreateByUserIn) (out *dto.OrderCreateByUserOut, err error) {
	regionLocationOut, err := service.Region().Location(ctx, &dto.RegionLocationIn{
		Longitude: in.OriginLongitude,
		Latitude:  in.OriginLatitude,
	})
	if err != nil {
		return
	}

	billingRuleDetailsOut, err := service.Billing().RuleDetails(ctx, &dto.BillingRuleDetailsIn{
		RuleID: regionLocationOut.RuleID,
		Time:   gtime.Now().Format("H:i"),
	})
	if err != nil {
		return
	}

	userCheckOrderCreateOut, err := service.User().CheckOrderCreate(ctx, &dto.UserCheckOrderCreateIn{
		UserID:               in.UserID,
		OrderType:            in.OrderType,
		PassengerPhoneNumber: in.PassengerPhoneNumber,
		PaymentType:          in.PaymentType,
	})
	if err != nil {
		return
	}

	orderID := util.Unique()

	if err = model.Transaction[po.Order](ctx, dao.Order, func(ctx context.Context, _ gdb.TX) (err error) {
		if _, err = model.InsertOne[po.Order](ctx, dao.Order, &do.Order{
			OrderId:              orderID,
			OrderType:            in.OrderType,
			RegionId:             regionLocationOut.RegionID,
			UserId:               userCheckOrderCreateOut.UserID,
			OrdererPhoneNumber:   userCheckOrderCreateOut.OrdererPhoneNumber,
			OrdererName:          userCheckOrderCreateOut.OrdererName,
			PassengerPhoneNumber: userCheckOrderCreateOut.PassengerPhoneNumber,
			PassengerName:        userCheckOrderCreateOut.PassengerName,
			OriginAddress:        in.OriginAddress,
			OriginLongitude:      in.OriginLongitude,
			OriginLatitude:       in.OriginLatitude,
			DestinationAddress:   in.DestinationAddress,
			DestinationLongitude: in.DestinationLongitude,
			DestinationLatitude:  in.DestinationLatitude,
			EstimateId:           in.EstimateID,
			RuleId:               regionLocationOut.RuleID,
			PaymentType:          userCheckOrderCreateOut.PaymentType,
			Status:               constant.OrderStatusDispatching,
			DispatchedAt:         gtime.Now(),
		}, model.WithInvalidateUK(gdb.Map{
			dao.Order.OrderId: orderID,
		})); err != nil {
			return
		}
		if _, err = model.InsertOne[po.OrderBilling](ctx, dao.OrderBilling, &do.OrderBilling{
			OrderId:         orderID,
			RuleId:          regionLocationOut.RuleID,
			RuleDetails:     billingRuleDetailsOut.RuleDetails,
			DirectionPolicy: billingRuleDetailsOut.DirectionPolicy,
		}, model.WithInvalidateUK(gdb.Map{
			dao.OrderBilling.OrderId: orderID,
		})); err != nil {
			return
		}
		if err = model.UpdateOneOrFail[po.UserOrder](ctx, dao.UserOrder, &do.UserOrder{
			OrderId: orderID,
		}, model.WithUK(
			dao.UserOrder.UserId, userCheckOrderCreateOut.UserID,
		), model.WithCondition(gdb.Map{
			dao.UserOrder.OrderId: "",
		})); err != nil {
			if errcode.Is(err, errcode.ErrOperationFailed) {
				err = errcode.New(err, "下单失败，请稍后再试")
			}
		}
		return
	}); err != nil {
		return
	}

	return &dto.OrderCreateByUserOut{
		OrderID: orderID,
	}, nil
}
