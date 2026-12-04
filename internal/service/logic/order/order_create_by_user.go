package order

import (
	"context"

	"github.com/tidwall/geojson/geometry"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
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

	regionFenceOut, err := service.Region().Fence(ctx, &dto.RegionFenceIn{
		RegionID: regionLocationOut.RegionID,
	})
	if err != nil {
		return
	}

	now := gtime.Now()

	orderModeDetailsOut, err := service.Order().ModeDetails(ctx, &dto.OrderModeDetailsIn{
		ModeID: regionLocationOut.ModeID,
		Time:   now.Format("H:i"),
	})
	if err != nil {
		return
	}

	orderPrepareCreateOut, err := service.Order().PrepareCreate(ctx, &dto.OrderPrepareCreateIn{
		UserID:               in.UserID,
		OrderType:            in.OrderType,
		PassengerPhoneNumber: in.PassengerPhoneNumber,
		OriginAddress:        in.OriginAddress,
		OriginLongitude:      in.OriginLongitude,
		OriginLatitude:       in.OriginLatitude,
		DestinationAddress:   in.DestinationAddress,
		DestinationLongitude: in.DestinationLongitude,
		DestinationLatitude:  in.DestinationLatitude,
		EstimateID:           in.EstimateID,
		PaymentType:          in.PaymentType,
		Now:                  now,
	})
	if err != nil {
		return
	}

	orderID := util.Unique(now)
	isInRegion := !regionFenceOut.Polygon.Empty() && regionFenceOut.Polygon.ContainsPoint(geometry.Point{
		X: in.OriginLongitude,
		Y: in.OriginLatitude,
	})
	content := orderPrepareCreateOut.OrdererName + "下单"
	if in.OrderType == constant.OrderTypeFriend {
		content = orderPrepareCreateOut.OrdererName + "帮朋友叫"
	}

	if err = model.Transaction[po.Order](ctx, dao.Order, func(ctx context.Context, _ gdb.TX) (err error) {
		if err = model.UpdateOneOrFail[po.UserOrderCurrent](ctx, dao.UserOrderCurrent, &do.UserOrderCurrent{
			OrderId: orderID,
			Version: model.Increment(dao.UserOrderCurrent.Version, 1),
		}, model.WithUK(gdb.Map{
			dao.UserOrderCurrent.UserId: orderPrepareCreateOut.UserID,
		}), model.WithCondition(gdb.Map{
			dao.UserOrderCurrent.OrderId: "",
		})); err != nil {
			if errcode.Is(err, errcode.ErrOperationFailed) {
				err = errcode.New(err, "存在进行中订单")
			}
			return
		}

		if in.OrderType == constant.OrderTypeFriend {
			date := now.Format("Y-m-d")

			if _, err = model.Insert[po.UserOrderFriend](ctx, dao.UserOrderFriend, &do.UserOrderFriend{
				UserId: in.UserID,
				Date:   now,
			}, model.WithInvalidateUK(gdb.Map{
				dao.UserOrderFriend.UserId: in.UserID,
				dao.UserOrderFriend.Date:   date,
			}), model.WithDuplicate(gdb.Map{
				dao.UserOrderFriend.OrderCount: gdb.Raw(dao.UserOrderFriend.OrderCount),
			})); err != nil {
				return
			}

			if err = model.UpdateOneOrFail[po.UserOrderFriend](ctx, dao.UserOrderFriend, &do.UserOrderFriend{
				OrderCount: model.Increment(dao.UserOrderFriend.OrderCount, 1),
			}, model.WithUK(gdb.Map{
				dao.UserOrderFriend.UserId: in.UserID,
				dao.UserOrderFriend.Date:   date,
			}), model.WithCondition(gdb.Map{
				model.WhereLT(dao.UserOrderFriend.OrderCount): constant.UserDailyFriendOrderCreateLimit,
			})); err != nil {
				if errcode.Is(err, errcode.ErrOperationFailed) {
					err = errcode.New(errcode.ErrValidationFailed, "今日帮朋友叫单次数已达上限")
				}
				return
			}
		}

		if _, err = model.Insert[po.Order](ctx, dao.Order, &do.Order{
			OrderId:              orderID,
			OrderType:            in.OrderType,
			RegionId:             regionLocationOut.RegionID,
			UserId:               orderPrepareCreateOut.UserID,
			OrdererPhoneNumber:   orderPrepareCreateOut.OrdererPhoneNumber,
			OrdererName:          orderPrepareCreateOut.OrdererName,
			PassengerPhoneNumber: orderPrepareCreateOut.PassengerPhoneNumber,
			PassengerName:        orderPrepareCreateOut.PassengerName,
			OriginAddress:        in.OriginAddress,
			OriginLongitude:      in.OriginLongitude,
			OriginLatitude:       in.OriginLatitude,
			DestinationAddress:   in.DestinationAddress,
			DestinationLongitude: in.DestinationLongitude,
			DestinationLatitude:  in.DestinationLatitude,
			EstimateId:           in.EstimateID,
			ModeId:               regionLocationOut.ModeID,
			DispatchPolicy:       orderModeDetailsOut.DispatchPolicy,
			PaymentType:          orderPrepareCreateOut.PaymentType,
			IsInRegion:           isInRegion,
			Status:               constant.OrderStatusCreated,
			CreatedAt:            now,
		}, model.WithInvalidateUK(gdb.Map{
			dao.Order.OrderId: orderID,
		})); err != nil {
			return
		}

		if _, err = model.Insert[po.OrderBilling](ctx, dao.OrderBilling, &do.OrderBilling{
			OrderId:         orderID,
			RuleDetails:     orderModeDetailsOut.RuleDetails,
			DirectionPolicy: orderModeDetailsOut.DirectionPolicy,
			Status:          constant.OrderBillingStatusNotStarted,
			CreatedAt:       now,
		}, model.WithInvalidateUK(gdb.Map{
			dao.OrderBilling.OrderId: orderID,
		})); err != nil {
			return
		}

		if _, err = model.Insert[po.OrderDispatchSchedule](ctx, dao.OrderDispatchSchedule, &do.OrderDispatchSchedule{
			OrderId:        orderID,
			DispatchPolicy: orderModeDetailsOut.DispatchPolicy,
			NextAt:         now,
			DeadlineAt:     now.Add(constant.OrderDispatchTimeout),
			CreatedAt:      now,
		}, model.WithInvalidateUK(gdb.Map{
			dao.OrderDispatchSchedule.OrderId: orderID,
		})); err != nil {
			return
		}

		_, err = model.Insert[po.OrderLog](ctx, dao.OrderLog, &do.OrderLog{
			OrderId:      orderID,
			OperatorId:   orderPrepareCreateOut.OrdererID,
			OperatorType: constant.IdentityTypeUser,
			OperatorName: orderPrepareCreateOut.OrdererName,
			Content:      content,
			CreatedAt:    now,
		})
		return
	}, model.WithTXRetries(1)); err != nil {
		return
	}

	if _, svcErr := service.MQ().OrderDispatch(ctx, &dto.MQOrderDispatchIn{
		OrderID:        orderID,
		DispatchPolicy: orderModeDetailsOut.DispatchPolicy,
	}); svcErr != nil {
		g.Log().Error(ctx, svcErr)
	}

	return &dto.OrderCreateByUserOut{
		OrderID: orderID,
	}, nil
}
