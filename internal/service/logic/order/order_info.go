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
//   - in.OrderID: 用户编号
//
// 返回:
//   - out.OrderType: 订单类型；MYSELF=给自己叫，FRIEND=帮朋友叫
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
//   - out.RuleID: 规则编号
//   - out.DriverID: 司机编号
//   - out.DriverPhoneNumber: 司机手机号码
//   - out.DriverName: 司机名称
//   - out.PaymentType: 支付类型；ORDERER=下单人支付，PASSENGER=乘车人支付
//   - out.PaymentMethod: 支付方式；ONLINE=线上支付，OFFLINE=下线支付
//   - out.PaymentAmount: 支付金额；单位：元
//   - out.TotalAmount: 总金额；单位：元
//   - out.IsEvaluate: 是否已评价
//   - out.IsInvoice: 是否已开票
//   - out.Status: 状态；CREATED=已下单，DISPATCHING=派单中，ACCEPTED=已接单，READIED=已就位，WAITING=等候中，DRIVING=行驶中，WAITING_MIDWAY=中途等候，ARRIVED=已到达，UNPAID=未支付，PAID=已支付，CANCELLED=已取消
//   - out.CancelType: 取消类型；USER=用户取消，DRIVER=司机取消，ADMIN=管理员取消，SYSTEM=系统取消
//   - out.CancelReason: 取消原因
//   - out.DispatchedAt: 派单时间
//   - out.AcceptedAt: 接单时间
//   - out.ReadiedAt: 就位时间
//   - out.DrivenAt: 行驶时间
//   - out.ArrivedAt: 到达时间
//   - out.PaidAt: 支付时间
//   - out.CancelledAt: 取消时间
//   - out.CreatedAt: 创建时间
//   - out.UpdatedAt: 更新时间
//   - out.Version: 乐观锁版本号
//   - err: 错误
func (o *Order) Info(ctx context.Context, in *dto.OrderInfoIn) (out *dto.OrderInfoOut, err error) {
	orderInfoOut, err := service.Order().InfoOrNil(ctx, in)
	if err != nil {
		return
	}
	if orderInfoOut == nil {
		err = errcode.New(errcode.ErrValidationFailed, "订单不存在")
		return
	}

	return orderInfoOut, nil
}

// InfoOrNil 订单信息，不存在则返回nil
//
// 参数:
//   - ctx: 上下文
//   - in.OrderID: 用户编号
//
// 返回:
//   - out.OrderType: 订单类型；MYSELF=给自己叫，FRIEND=帮朋友叫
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
//   - out.RuleID: 规则编号
//   - out.DriverID: 司机编号
//   - out.DriverPhoneNumber: 司机手机号码
//   - out.DriverName: 司机名称
//   - out.PaymentType: 支付类型；ORDERER=下单人支付，PASSENGER=乘车人支付
//   - out.PaymentMethod: 支付方式；ONLINE=线上支付，OFFLINE=下线支付
//   - out.PaymentAmount: 支付金额；单位：元
//   - out.TotalAmount: 总金额；单位：元
//   - out.IsEvaluate: 是否已评价
//   - out.IsInvoice: 是否已开票
//   - out.Status: 状态；CREATED=已下单，DISPATCHING=派单中，ACCEPTED=已接单，READIED=已就位，WAITING=等候中，DRIVING=行驶中，WAITING_MIDWAY=中途等候，ARRIVED=已到达，UNPAID=未支付，PAID=已支付，CANCELLED=已取消
//   - out.CancelType: 取消类型；USER=用户取消，DRIVER=司机取消，ADMIN=管理员取消，SYSTEM=系统取消
//   - out.CancelReason: 取消原因
//   - out.DispatchedAt: 派单时间
//   - out.AcceptedAt: 接单时间
//   - out.ReadiedAt: 就位时间
//   - out.DrivenAt: 行驶时间
//   - out.ArrivedAt: 到达时间
//   - out.PaidAt: 支付时间
//   - out.CancelledAt: 取消时间
//   - out.CreatedAt: 创建时间
//   - out.UpdatedAt: 更新时间
//   - out.Version: 乐观锁版本号
//   - err: 错误
func (o *Order) InfoOrNil(ctx context.Context, in *dto.OrderInfoIn) (out *dto.OrderInfoOut, err error) {
	orderEntity, err := model.FindOne[po.Order](ctx, dao.Order, model.WithUK(gdb.Map{
		dao.Order.OrderId: in.OrderID,
	}))
	if err != nil || orderEntity == nil {
		return
	}

	return &dto.OrderInfoOut{
		OrderType:            orderEntity.OrderType,
		RegionID:             orderEntity.RegionId,
		UserID:               orderEntity.UserId,
		OrdererPhoneNumber:   orderEntity.OrdererPhoneNumber,
		OrdererName:          orderEntity.OrdererName,
		PassengerPhoneNumber: orderEntity.PassengerPhoneNumber,
		PassengerName:        orderEntity.PassengerName,
		OriginAddress:        orderEntity.OriginAddress,
		OriginLongitude:      orderEntity.OriginLongitude,
		OriginLatitude:       orderEntity.OriginLatitude,
		DestinationAddress:   orderEntity.DestinationAddress,
		DestinationLongitude: orderEntity.DestinationLongitude,
		DestinationLatitude:  orderEntity.DestinationLatitude,
		EndAddress:           orderEntity.EndAddress,
		EndLongitude:         orderEntity.EndLongitude,
		EndLatitude:          orderEntity.EndLatitude,
		EstimateID:           orderEntity.EstimateId,
		RuleID:               orderEntity.RuleId,
		DriverID:             orderEntity.DriverId,
		DriverPhoneNumber:    orderEntity.DriverPhoneNumber,
		DriverName:           orderEntity.DriverName,
		PaymentType:          orderEntity.PaymentType,
		PaymentMethod:        orderEntity.PaymentMethod,
		PaymentAmount:        orderEntity.PaymentAmount,
		TotalAmount:          orderEntity.TotalAmount,
		IsEvaluate:           gconv.Bool(orderEntity.IsEvaluate),
		IsInvoice:            gconv.Bool(orderEntity.IsInvoice),
		Status:               orderEntity.Status,
		CancelType:           orderEntity.CancelType,
		CancelReason:         orderEntity.CancelReason,
		DispatchedAt:         orderEntity.DispatchedAt,
		AcceptedAt:           orderEntity.AcceptedAt,
		ReadiedAt:            orderEntity.ReadiedAt,
		DrivenAt:             orderEntity.DrivenAt,
		ArrivedAt:            orderEntity.ArrivedAt,
		PaidAt:               orderEntity.PaidAt,
		CancelledAt:          orderEntity.CancelledAt,
		CreatedAt:            orderEntity.CreatedAt,
		UpdatedAt:            orderEntity.UpdatedAt,
		Version:              orderEntity.Version,
	}, nil
}
