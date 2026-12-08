package driver

import (
	"context"

	"saas-dd-business/api/driver/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) OrderArrivedDestination(ctx context.Context, req *v1.OrderArrivedDestinationReq) (res *v1.OrderArrivedDestinationRes, err error) {
	if _, err = service.Order().ArrivedDestinationByDriver(ctx, &dto.OrderArrivedDestinationByDriverIn{
		DriverID:  req.IdentityID,
		OrderID:   req.OrderID,
		Longitude: req.Longitude,
		Latitude:  req.Latitude,
	}); err != nil {
		return
	}

	return &v1.OrderArrivedDestinationRes{}, nil
}
