package order

import (
	"context"

	"github.com/lowe21/lxv/pkg/errcode"

	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// InfoByUser 用户订单信息
//
// 参数:
//   - ctx: 上下文
//   - in.UserID: 用户编号
//   - in.OrderID: 订单编号
//
// 返回:
//   - out.OriginAddress: 出发地
//   - out.OriginLongitude: 出发地经度
//   - out.OriginLatitude: 出发地纬度
//   - out.DestinationAddress: 目的地
//   - out.DestinationLongitude: 目的地经度
//   - out.DestinationLatitude: 目的地纬度
//   - out.EndAddress: 结束地
//   - out.EndLongitude: 结束地经度
//   - out.EndLatitude: 结束地纬度
//   - out.DriverID: 司机编号
//   - out.DriverName: 司机名称
//   - out.PaymentMethod: 支付方式；ONLINE=线上支付，OFFLINE=线下支付
//   - out.PaymentAmount: 支付金额；单位：元
//   - out.OrderAmount: 订单金额；单位：元
//   - out.TotalAmount: 总金额；单位：元
//   - out.IsEvaluate: 是否已评价
//   - out.IsInvoice: 是否已开票
//   - out.Status: 状态；CREATED=已下单，DISPATCHING=派单中，ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=到达出发地，WAITING=等候中，DRIVING=行驶中，ARRIVED_DESTINATION=到达目的地，UNPAID=未支付，PAID=已支付，CANCELLED=已取消
//   - out.PaidAt: 支付时间
//   - out.CancelledAt: 取消时间
//   - out.CreatedAt: 创建时间
//   - out.Version: 版本
//   - err: 错误
func (o *Order) InfoByUser(ctx context.Context, in *dto.OrderInfoByUserIn) (out *dto.OrderInfoByUserOut, err error) {
	orderInfoOut, err := service.Order().Info(ctx, &dto.OrderInfoIn{
		OrderID: in.OrderID,
	})
	if err != nil {
		return
	}
	if orderInfoOut.UserID != in.UserID {
		err = errcode.New(errcode.ErrNotFound, "订单不存在")
		return
	}

	return &dto.OrderInfoByUserOut{
		OriginAddress:        orderInfoOut.OriginAddress,
		OriginLongitude:      orderInfoOut.OriginLongitude,
		OriginLatitude:       orderInfoOut.OriginLatitude,
		DestinationAddress:   orderInfoOut.DestinationAddress,
		DestinationLongitude: orderInfoOut.DestinationLongitude,
		DestinationLatitude:  orderInfoOut.DestinationLatitude,
		EndAddress:           orderInfoOut.EndAddress,
		EndLongitude:         orderInfoOut.EndLongitude,
		EndLatitude:          orderInfoOut.EndLatitude,
		DriverID:             orderInfoOut.DriverID,
		DriverName:           orderInfoOut.DriverName,
		PaymentMethod:        orderInfoOut.PaymentMethod,
		PaymentAmount:        orderInfoOut.PaymentAmount,
		OrderAmount:          orderInfoOut.OrderAmount,
		TotalAmount:          orderInfoOut.TotalAmount,
		IsEvaluate:           orderInfoOut.IsEvaluate,
		IsInvoice:            orderInfoOut.IsInvoice,
		Status:               orderInfoOut.Status,
		PaidAt:               orderInfoOut.PaidAt,
		CancelledAt:          orderInfoOut.CancelledAt,
		CreatedAt:            orderInfoOut.CreatedAt,
		Version:              orderInfoOut.Version,
	}, nil
}
