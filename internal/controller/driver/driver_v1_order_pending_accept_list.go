package driver

import (
	"context"

	"saas-dd-business/api/driver/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) OrderPendingAcceptList(ctx context.Context, req *v1.OrderPendingAcceptListReq) (res *v1.OrderPendingAcceptListRes, err error) {
	out, err := service.Order().PendingAcceptListByDriver(ctx, &dto.OrderPendingAcceptListByDriverIn{
		DriverID: req.IdentityID,
	})
	if err != nil {
		return
	}

	list := make([]*v1.OrderPendingAcceptItem, len(out.List))
	for i, item := range out.List {
		list[i] = &v1.OrderPendingAcceptItem{
			OrderID:            item.OrderID,
			OriginAddress:      item.OriginAddress,
			DestinationAddress: item.DestinationAddress,
		}
	}

	return &v1.OrderPendingAcceptListRes{
		List: list,
	}, nil
}
