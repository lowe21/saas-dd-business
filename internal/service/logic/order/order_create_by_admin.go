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

// CreateByAdmin 管理员下单
//
// 参数:
//   - ctx: 上下文
//   - in.AdminID: 管理员编号
//   - in.RegionID: 区域编号
//   - in.ModeID: 模式编号
//   - in.UserPhoneNumber: 用户手机号码
//   - in.OriginAddress: 出发地
//   - in.OriginLongitude: 出发地经度
//   - in.OriginLatitude: 出发地纬度
//   - in.DestinationAddress: 目的地
//   - in.DestinationLongitude: 目的地经度
//   - in.DestinationLatitude: 目的地纬度
//   - in.EstimateID: 预估编号
//   - in.DispatchPolicy: 派单策略；SYSTEM=系统派单，MIXED=混合派单，GRAB=抢单
//
// 返回:
//   - out.OrderID: 订单编号
//   - err: 错误
func (o *Order) CreateByAdmin(ctx context.Context, in *dto.OrderCreateByAdminIn) (out *dto.OrderCreateByAdminOut, err error) {
	regionLocationOut, err := service.Region().Location(ctx, &dto.RegionLocationIn{
		RegionID: in.RegionID,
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
		RegionID: in.RegionID,
		ModeID:   in.ModeID,
		Time:     now.Format("H:i"),
	})
	if err != nil {
		return
	}

	orderCreatePrepareOut, err := service.Order().CreatePrepareByAdmin(ctx, &dto.OrderCreatePrepareByAdminIn{
		AdminID:              in.AdminID,
		UserPhoneNumber:      in.UserPhoneNumber,
		OriginAddress:        in.OriginAddress,
		OriginLongitude:      in.OriginLongitude,
		OriginLatitude:       in.OriginLatitude,
		DestinationAddress:   in.DestinationAddress,
		DestinationLongitude: in.DestinationLongitude,
		DestinationLatitude:  in.DestinationLatitude,
		EstimateID:           in.EstimateID,
		Now:                  now,
	})
	if err != nil {
		return
	}

	orderID := util.Unique(now)

	if err = model.Transaction[po.Order](ctx, dao.Order, func(ctx context.Context, _ gdb.TX) (err error) {
		if err = model.UpdateOneOrFail[po.UserOrderCurrent](ctx, dao.UserOrderCurrent, &do.UserOrderCurrent{
			OrderId: orderID,
			Version: model.Increment(dao.UserOrderCurrent.Version, 1),
		}, model.WithUK(gdb.Map{
			dao.UserOrderCurrent.UserId: orderCreatePrepareOut.UserID,
		}), model.WithCondition(gdb.Map{
			dao.UserOrderCurrent.OrderId: "",
		})); err != nil {
			if errcode.Is(err, errcode.ErrOperationFailed) {
				err = errcode.New(err, "存在进行中或未支付订单")
			}
			return
		}

		if _, err = model.Insert[po.Order](ctx, dao.Order, &do.Order{
			OrderId:              orderID,
			OrderType:            constant.OrderTypeMyself,
			OrderSource:          constant.OrderSourceAdmin,
			RegionId:             regionLocationOut.RegionID,
			UserId:               orderCreatePrepareOut.UserID,
			OrdererPhoneNumber:   orderCreatePrepareOut.OrdererPhoneNumber,
			OrdererName:          orderCreatePrepareOut.OrdererName,
			PassengerPhoneNumber: orderCreatePrepareOut.PassengerPhoneNumber,
			PassengerName:        orderCreatePrepareOut.PassengerName,
			OriginAddress:        in.OriginAddress,
			OriginLongitude:      in.OriginLongitude,
			OriginLatitude:       in.OriginLatitude,
			DestinationAddress:   in.DestinationAddress,
			DestinationLongitude: in.DestinationLongitude,
			DestinationLatitude:  in.DestinationLatitude,
			EstimateId:           in.EstimateID,
			ModeId:               in.ModeID,
			DispatchPolicy:       in.DispatchPolicy,
			PaymentType:          constant.PaymentTypePassenger,
			IsInRegion: !regionFenceOut.Polygon.Empty() && regionFenceOut.Polygon.ContainsPoint(geometry.Point{
				X: in.OriginLongitude,
				Y: in.OriginLatitude,
			}),
			Status:    constant.OrderStatusCreated,
			CreatedAt: now,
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
			DispatchPolicy: in.DispatchPolicy,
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
			OperatorId:   orderCreatePrepareOut.OrdererID,
			OperatorType: constant.IdentityTypeAdmin,
			OperatorName: orderCreatePrepareOut.OrdererName,
			Content:      "后台下单",
			CreatedAt:    now,
		})
		return
	}, model.WithTXRetries(1)); err != nil {
		return
	}

	if _, svcErr := service.MQ().OrderDispatch(ctx, &dto.MQOrderDispatchIn{
		OrderID:        orderID,
		DispatchPolicy: in.DispatchPolicy,
	}); svcErr != nil {
		g.Log().Error(ctx, svcErr)
	}

	return &dto.OrderCreateByAdminOut{
		OrderID: orderID,
	}, nil
}
