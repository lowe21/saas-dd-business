package driver

import (
	"context"

	"saas-dd-business/api/driver/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) LocationReport(ctx context.Context, req *v1.LocationReportReq) (res *v1.LocationReportRes, err error) {
	if _, err = service.Driver().LocationReport(ctx, &dto.DriverLocationReportIn{
		DriverID:  req.IdentityID,
		Longitude: req.Longitude,
		Latitude:  req.Latitude,
		Timestamp: req.Timestamp,
	}); err != nil {
		return
	}

	return &v1.LocationReportRes{}, nil
}
