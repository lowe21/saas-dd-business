package driver

import (
	"context"

	"saas-dd-business/api/driver/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) OrderAccept(ctx context.Context, req *v1.OrderAcceptReq) (res *v1.OrderAcceptRes, err error) {
	if _, err = service.Order().AcceptByDriver(ctx, &dto.OrderAcceptByDriverIn{
		DriverID:  req.IdentityID,
		OrderID:   req.OrderID,
		Longitude: req.Longitude,
		Latitude:  req.Latitude,
	}); err != nil {
		return
	}

	return &v1.OrderAcceptRes{}, nil
}
