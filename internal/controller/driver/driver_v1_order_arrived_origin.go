package driver

import (
	"context"

	"saas-dd-business/api/driver/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) OrderArrivedOrigin(ctx context.Context, req *v1.OrderArrivedOriginReq) (res *v1.OrderArrivedOriginRes, err error) {
	if _, err = service.Order().ArrivedOriginByDriver(ctx, &dto.OrderArrivedOriginByDriverIn{
		DriverID:  req.IdentityID,
		OrderID:   req.OrderID,
		Longitude: req.Longitude,
		Latitude:  req.Latitude,
	}); err != nil {
		return
	}

	return &v1.OrderArrivedOriginRes{}, nil
}
