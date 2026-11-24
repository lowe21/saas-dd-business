package order

import (
	"context"

	"github.com/gogf/gf/v2/os/gtime"

	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// CancelInfoByDriver 司机订单取消信息
//
// 参数:
//   - ctx: 上下文
//   - in.DriverID: 司机编号
//   - in.OrderID: 订单编号
//
// 返回:
//   - out.CancelCountLeft: 剩余取消次数
//   - err: 错误
func (o *Order) CancelInfoByDriver(ctx context.Context, in *dto.OrderCancelInfoByDriverIn) (out *dto.OrderCancelInfoByDriverOut, err error) {
	now := gtime.Now()

	orderInfoOut, err := service.Order().InfoByDriver(ctx, &dto.OrderInfoByDriverIn{
		DriverID: in.DriverID,
		OrderID:  in.OrderID,
	})
	if err != nil {
		return
	}

	if _, err = service.Order().CheckCancelByDriver(ctx, &dto.OrderCheckCancelByDriverIn{
		Status: orderInfoOut.Status,
	}); err != nil {
		return
	}

	driverOrderCancelOut, err := service.Driver().OrderCancel(ctx, &dto.DriverOrderCancelIn{
		DriverID: in.DriverID,
		Date:     now.Format("Y-m-d"),
	})
	if err != nil {
		return
	}

	return &dto.OrderCancelInfoByDriverOut{
		CancelCountLeft: driverOrderCancelOut.CancelCountLeft,
	}, nil
}
