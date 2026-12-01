package driver

import (
	"context"

	"saas-dd-business/api/driver/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) OrderWaiting(ctx context.Context, req *v1.OrderWaitingReq) (res *v1.OrderWaitingRes, err error) {
	if _, err = service.Order().WaitingByDriver(ctx, &dto.OrderWaitingByDriverIn{
		DriverID:  req.IdentityID,
		OrderID:   req.OrderID,
		Longitude: req.Longitude,
		Latitude:  req.Latitude,
	}); err != nil {
		return
	}

	return &v1.OrderWaitingRes{}, nil
}
