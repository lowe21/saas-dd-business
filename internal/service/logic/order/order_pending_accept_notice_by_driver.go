package order

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"

	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// PendingAcceptNoticeByDriver 通知司机待接订单
//
// 参数:
//   - ctx: 上下文
//   - in.DriverID: 司机编号
//
// 返回:
//   - out: 无
//   - err: 错误
func (o *Order) PendingAcceptNoticeByDriver(ctx context.Context, in *dto.OrderPendingAcceptNoticeByDriverIn) (out *dto.OrderPendingAcceptNoticeByDriverOut, err error) {
	orderPendingAcceptListOut, err := service.Order().PendingAcceptListByDriver(ctx, &dto.OrderPendingAcceptListByDriverIn{
		DriverID: in.DriverID,
	})
	if err != nil {
		return
	}

	for _, item := range orderPendingAcceptListOut.List {
		if item.IsGrab {
			if _, svcErr := service.Notice().DriverOrderGrab(ctx, &dto.NoticeDriverOrderGrabIn{
				DriverID:           in.DriverID,
				OrderID:            item.OrderID,
				OriginAddress:      item.OriginAddress,
				DestinationAddress: item.DestinationAddress,
			}); svcErr != nil {
				g.Log().Error(ctx, svcErr)
			}
		} else {
			if _, svcErr := service.Notice().DriverOrderAccept(ctx, &dto.NoticeDriverOrderAcceptIn{
				DriverID:           in.DriverID,
				OrderID:            item.OrderID,
				OriginAddress:      item.OriginAddress,
				DestinationAddress: item.DestinationAddress,
			}); svcErr != nil {
				g.Log().Error(ctx, svcErr)
			}
		}
	}

	return &dto.OrderPendingAcceptNoticeByDriverOut{}, nil
}
