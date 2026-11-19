package driver

import (
	"context"

	"saas-dd-business/api/driver/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) ListeningChange(ctx context.Context, req *v1.ListeningChangeReq) (res *v1.ListeningChangeRes, err error) {
	if _, err = service.Driver().ListeningChange(ctx, &dto.DriverListeningChangeIn{
		DriverID:  req.IdentityID,
		Longitude: req.Longitude,
		Latitude:  req.Latitude,
		Status:    req.Status,
	}); err != nil {
		return
	}

	return &v1.ListeningChangeRes{}, nil
}
