package order

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/util/gconv"

	"github.com/lowe21/lxv/pkg/errcode"
	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// Info 订单信息
//
// 参数:
//   - ctx: 上下文
//   - in.OrderID: 订单编号
//
// 返回:
//   - out.OrderType: 订单类型；MYSELF=给自己叫，FRIEND=帮朋友叫
//   - out.OrderSource: 订单来源；USER=用户下单，DRIVER=司机下单，ADMIN=后台下单，CHANNEL=渠道订单
//   - out.RegionID: 区域编号
//   - out.UserID: 用户编号
//   - out.OrdererPhoneNumber: 下单人手机号码
//   - out.OrdererName: 下单人名称
//   - out.PassengerPhoneNumber: 乘车人手机号码
//   - out.PassengerName: 乘车人名称
//   - out.OriginAddress: 出发地
//   - out.OriginLongitude: 出发地经度
//   - out.OriginLatitude: 出发地纬度
//   - out.DestinationAddress: 目的地
//   - out.DestinationLongitude: 目的地经度
//   - out.DestinationLatitude: 目的地纬度
//   - out.EndAddress: 结束地
//   - out.EndLongitude: 结束地经度
//   - out.EndLatitude: 结束地纬度
//   - out.EstimateID: 预估编号
//   - out.ModeID: 模式编号
//   - out.DispatchPolicy: 派单策略；SYSTEM=系统派单，MIXED=混合派单，GRAB=抢单
//   - out.DriverID: 司机编号
//   - out.DriverPhoneNumber: 司机手机号码
//   - out.DriverName: 司机名称
//   - out.PaymentType: 支付类型；ORDERER=下单人支付，PASSENGER=乘车人支付
//   - out.PaymentMethod: 支付方式；ONLINE=线上支付，OFFLINE=下线支付
//   - out.PaymentAmount: 支付金额；单位：元
//   - out.OrderAmount: 订单金额；单位：元
//   - out.TotalAmount: 总金额；单位：元
//   - out.IsInRegion: 是否区域内下单
//   - out.IsEvaluate: 是否已评价
//   - out.IsInvoice: 是否已开票
//   - out.Status: 状态；CREATED=已下单，DISPATCHING=派单中，ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=到达出发地，WAITING=等候中，DRIVING=行驶中，ARRIVED_DESTINATION=到达目的地，UNPAID=未支付，PAID=已支付，CANCELLED=已取消
//   - out.CancelType: 取消类型；USER=用户取消，DRIVER=司机取消，ADMIN=管理员取消，SYSTEM=系统取消
//   - out.CancelReason: 取消原因
//   - out.DispatchingAt: 派单时间
//   - out.AcceptedAt: 接单时间
//   - out.GoingOriginAt: 前往出发地时间
//   - out.ArrivedOriginAt: 到达出发地时间
//   - out.WaitingAt: 等候时间
//   - out.DrivingAt: 行驶时间
//   - out.ArrivedDestinationAt: 到达目的地时间
//   - out.PaidAt: 支付时间
//   - out.CancelledAt: 取消时间
//   - out.CreatedAt: 创建时间
//   - out.Version: 版本
//   - err: 错误
func (o *Order) Info(ctx context.Context, in *dto.OrderInfoIn) (out *dto.OrderInfoOut, err error) {
	out, err = service.Order().InfoOrNil(ctx, in)
	if err != nil {
		return
	}
	if out == nil {
		err = errcode.New(errcode.ErrNotFound, "订单不存在")
	}

	return
}

// InfoOrNil 订单信息，不存在则返回nil
//
// 参数:
//   - ctx: 上下文
//   - in.OrderID: 订单编号
//
// 返回:
//   - out.OrderType: 订单类型；MYSELF=给自己叫，FRIEND=帮朋友叫
//   - out.OrderSource: 订单来源；USER=用户下单，DRIVER=司机下单，ADMIN=后台下单，CHANNEL=渠道订单
//   - out.RegionID: 区域编号
//   - out.UserID: 用户编号
//   - out.OrdererPhoneNumber: 下单人手机号码
//   - out.OrdererName: 下单人名称
//   - out.PassengerPhoneNumber: 乘车人手机号码
//   - out.PassengerName: 乘车人名称
//   - out.OriginAddress: 出发地
//   - out.OriginLongitude: 出发地经度
//   - out.OriginLatitude: 出发地纬度
//   - out.DestinationAddress: 目的地
//   - out.DestinationLongitude: 目的地经度
//   - out.DestinationLatitude: 目的地纬度
//   - out.EndAddress: 结束地
//   - out.EndLongitude: 结束地经度
//   - out.EndLatitude: 结束地纬度
//   - out.EstimateID: 预估编号
//   - out.ModeID: 模式编号
//   - out.DispatchPolicy: 派单策略；SYSTEM=系统派单，MIXED=混合派单，GRAB=抢单
//   - out.DriverID: 司机编号
//   - out.DriverPhoneNumber: 司机手机号码
//   - out.DriverName: 司机名称
//   - out.PaymentType: 支付类型；ORDERER=下单人支付，PASSENGER=乘车人支付
//   - out.PaymentMethod: 支付方式；ONLINE=线上支付，OFFLINE=下线支付
//   - out.PaymentAmount: 支付金额；单位：元
//   - out.OrderAmount: 订单金额；单位：元
//   - out.TotalAmount: 总金额；单位：元
//   - out.IsInRegion: 是否区域内下单
//   - out.IsEvaluate: 是否已评价
//   - out.IsInvoice: 是否已开票
//   - out.Status: 状态；CREATED=已下单，DISPATCHING=派单中，ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=到达出发地，WAITING=等候中，DRIVING=行驶中，ARRIVED_DESTINATION=到达目的地，UNPAID=未支付，PAID=已支付，CANCELLED=已取消
//   - out.CancelType: 取消类型；USER=用户取消，DRIVER=司机取消，ADMIN=管理员取消，SYSTEM=系统取消
//   - out.CancelReason: 取消原因
//   - out.DispatchingAt: 派单时间
//   - out.AcceptedAt: 接单时间
//   - out.GoingOriginAt: 前往出发地时间
//   - out.ArrivedOriginAt: 到达出发地时间
//   - out.WaitingAt: 等候时间
//   - out.DrivingAt: 行驶时间
//   - out.ArrivedDestinationAt: 到达目的地时间
//   - out.PaidAt: 支付时间
//   - out.CancelledAt: 取消时间
//   - out.CreatedAt: 创建时间
//   - out.Version: 版本
//   - err: 错误
func (o *Order) InfoOrNil(ctx context.Context, in *dto.OrderInfoIn) (out *dto.OrderInfoOut, err error) {
	entity, err := model.FindOne[po.Order](ctx, dao.Order, model.WithUK(gdb.Map{
		dao.Order.OrderId: in.OrderID,
	}))
	if err != nil || entity == nil {
		return
	}

	return &dto.OrderInfoOut{
		OrderType:            entity.OrderType,
		OrderSource:          entity.OrderSource,
		RegionID:             entity.RegionId,
		UserID:               entity.UserId,
		OrdererPhoneNumber:   entity.OrdererPhoneNumber,
		OrdererName:          entity.OrdererName,
		PassengerPhoneNumber: entity.PassengerPhoneNumber,
		PassengerName:        entity.PassengerName,
		OriginAddress:        entity.OriginAddress,
		OriginLongitude:      entity.OriginLongitude,
		OriginLatitude:       entity.OriginLatitude,
		DestinationAddress:   entity.DestinationAddress,
		DestinationLongitude: entity.DestinationLongitude,
		DestinationLatitude:  entity.DestinationLatitude,
		EndAddress:           entity.EndAddress,
		EndLongitude:         entity.EndLongitude,
		EndLatitude:          entity.EndLatitude,
		EstimateID:           entity.EstimateId,
		ModeID:               entity.ModeId,
		DispatchPolicy:       entity.DispatchPolicy,
		DriverID:             entity.DriverId,
		DriverPhoneNumber:    entity.DriverPhoneNumber,
		DriverName:           entity.DriverName,
		PaymentType:          entity.PaymentType,
		PaymentMethod:        entity.PaymentMethod,
		PaymentAmount:        entity.PaymentAmount,
		OrderAmount:          entity.OrderAmount,
		TotalAmount:          entity.TotalAmount,
		IsInRegion:           gconv.Bool(entity.IsInRegion),
		IsEvaluate:           gconv.Bool(entity.IsEvaluate),
		IsInvoice:            gconv.Bool(entity.IsInvoice),
		Status:               entity.Status,
		CancelType:           entity.CancelType,
		CancelReason:         entity.CancelReason,
		DispatchingAt:        entity.DispatchingAt,
		AcceptedAt:           entity.AcceptedAt,
		GoingOriginAt:        entity.GoingOriginAt,
		ArrivedOriginAt:      entity.ArrivedOriginAt,
		WaitingAt:            entity.WaitingAt,
		DrivingAt:            entity.DrivingAt,
		ArrivedDestinationAt: entity.ArrivedDestinationAt,
		PaidAt:               entity.PaidAt,
		CancelledAt:          entity.CancelledAt,
		CreatedAt:            entity.CreatedAt,
		Version:              entity.Version,
	}, nil
}
