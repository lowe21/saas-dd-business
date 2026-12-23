package driver

import (
	"context"

	"saas-dd-business/api/driver/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) RegionLocation(ctx context.Context, req *v1.RegionLocationReq) (res *v1.RegionLocationRes, err error) {
	out, err := service.Region().Location(ctx, &dto.RegionLocationIn{
		Longitude: req.Longitude,
		Latitude:  req.Latitude,
	})
	if err != nil {
		return
	}

	return &v1.RegionLocationRes{
		RegionID:   out.RegionID,
		RegionName: out.RegionName,
	}, nil
}
