package order

import (
	"context"

	"github.com/gogf/gf/v2/os/gtime"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// DispatchFail 派单失败
//
// 参数:
//   - ctx: 上下文
//   - in.OrderID: 订单编号
//   - in.Version: 版本
//
// 返回:
//   - out: 无
//   - err: 错误
func (o *Order) DispatchFail(ctx context.Context, in *dto.OrderDispatchFailIn) (out *dto.OrderDispatchFailOut, err error) {
	defer func() {
		if err == nil && out == nil {
			out = &dto.OrderDispatchFailOut{}
		}
	}()

	orderInfoOut, err := service.Order().InfoOrNil(ctx, &dto.OrderInfoIn{
		OrderID: in.OrderID,
	})
	if err != nil {
		return
	}
	if orderInfoOut == nil || (orderInfoOut.Status != constant.OrderStatusCreated && orderInfoOut.Status != constant.OrderStatusDispatching) {
		_, err = service.Order().DispatchFinish(ctx, &dto.OrderDispatchFinishIn{
			OrderID: in.OrderID,
		})
		return
	}

	orderDispatchScheduleInfoOut, err := service.Order().DispatchScheduleInfoOrNil(ctx, &dto.OrderDispatchScheduleInfoIn{
		OrderID: in.OrderID,
	})
	if err != nil || orderDispatchScheduleInfoOut == nil {
		return
	}
	if orderDispatchScheduleInfoOut.Version != in.Version {
		return
	}
	if !orderDispatchScheduleInfoOut.DeadlineAt.After(gtime.Now()) {
		_, err = service.MQ().OrderCancel(ctx, &dto.MQOrderCancelIn{
			OrderID:      in.OrderID,
			CancelReason: "派单超时",
			Version:      in.Version,
		})
		return
	}

	if _, err = service.MQ().OrderDispatch(ctx, &dto.MQOrderDispatchIn{
		OrderID:        in.OrderID,
		DispatchPolicy: orderDispatchScheduleInfoOut.DispatchPolicy,
		Version:        in.Version,
		Delay:          constant.OrderDispatchRetryDelay.Milliseconds(),
	}); err != nil {
		return
	}

	return &dto.OrderDispatchFailOut{}, nil
}
