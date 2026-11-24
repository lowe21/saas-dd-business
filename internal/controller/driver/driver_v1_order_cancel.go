package driver

import (
	"context"

	"saas-dd-business/api/driver/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) OrderCancel(ctx context.Context, req *v1.OrderCancelReq) (res *v1.OrderCancelRes, err error) {
	out, err := service.Order().CancelByDriver(ctx, &dto.OrderCancelByDriverIn{
		DriverID:      req.IdentityID,
		OrderID:       req.OrderID,
		OrderIDSuffix: req.OrderIDSuffix,
		CancelReason:  req.CancelReason,
	})
	if err != nil {
		return
	}

	return &v1.OrderCancelRes{
		CancelCountLeft: out.CancelCountLeft,
	}, nil
}
