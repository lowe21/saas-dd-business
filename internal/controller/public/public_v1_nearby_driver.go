package public

import (
	"context"

	"saas-dd-business/api/public/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) NearbyDriver(ctx context.Context, req *v1.NearbyDriverReq) (res *v1.NearbyDriverRes, err error) {
	out, err := service.API().PublicNearbyDriver(ctx, &dto.APIPublicNearbyDriverIn{
		Longitude: req.Longitude,
		Latitude:  req.Latitude,
	})
	if err != nil {
		return
	}

	return &v1.NearbyDriverRes{
		DriverCount:     out.DriverCount,
		EstimateFastest: out.EstimateFastest,
	}, nil
}
