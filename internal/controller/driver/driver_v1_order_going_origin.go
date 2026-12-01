package driver

import (
	"context"

	"saas-dd-business/api/driver/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) OrderGoingOrigin(ctx context.Context, req *v1.OrderGoingOriginReq) (res *v1.OrderGoingOriginRes, err error) {
	if _, err = service.Order().GoingOriginByDriver(ctx, &dto.OrderGoingOriginByDriverIn{
		DriverID:  req.IdentityID,
		OrderID:   req.OrderID,
		Longitude: req.Longitude,
		Latitude:  req.Latitude,
	}); err != nil {
		return
	}

	return &v1.OrderGoingOriginRes{}, nil
}
