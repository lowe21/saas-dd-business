package driver

import (
	"context"

	"saas-dd-business/api/driver/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) OrderCancelInfo(ctx context.Context, req *v1.OrderCancelInfoReq) (res *v1.OrderCancelInfoRes, err error) {
	out, err := service.Order().CancelInfoByDriver(ctx, &dto.OrderCancelInfoByDriverIn{
		DriverID: req.IdentityID,
		OrderID:  req.OrderID,
	})
	if err != nil {
		return
	}

	return &v1.OrderCancelInfoRes{
		CancelCountLeft: out.CancelCountLeft,
	}, nil
}
