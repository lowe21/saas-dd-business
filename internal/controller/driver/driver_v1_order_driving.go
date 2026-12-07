package driver

import (
	"context"

	"saas-dd-business/api/driver/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) OrderDriving(ctx context.Context, req *v1.OrderDrivingReq) (res *v1.OrderDrivingRes, err error) {
	if _, err = service.Order().DrivingByDriver(ctx, &dto.OrderDrivingByDriverIn{
		DriverID:  req.IdentityID,
		OrderID:   req.OrderID,
		Longitude: req.Longitude,
		Latitude:  req.Latitude,
	}); err != nil {
		return
	}

	return &v1.OrderDrivingRes{}, nil
}
