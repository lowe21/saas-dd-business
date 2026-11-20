package public

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"

	"saas-dd-business/api/public/v1"
	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) NearbyDriver(ctx context.Context, req *v1.NearbyDriverReq) (res *v1.NearbyDriverRes, err error) {
	geoSearchIdleDriverOut, err := service.Geo().SearchIdleDriver(ctx, &dto.GeoSearchIdleDriverIn{
		Longitude: req.Longitude,
		Latitude:  req.Latitude,
		Radius:    constant.GeoIdleDriverRadius,
	})
	if err != nil {
		g.Log().Error(ctx, err)
		return &v1.NearbyDriverRes{}, nil
	}

	driverCount := len(geoSearchIdleDriverOut.List)
	estimateFastest := 0

	if driverCount > 0 {
		lbsDirectionCyclingOut, svcErr := service.LBS().DirectionCycling(ctx, &dto.LBSDirectionCyclingIn{
			OriginLongitude:      geoSearchIdleDriverOut.List[0].Longitude,
			OriginLatitude:       geoSearchIdleDriverOut.List[0].Latitude,
			DestinationLongitude: req.Longitude,
			DestinationLatitude:  req.Latitude,
		})
		if svcErr != nil {
			g.Log().Error(ctx, svcErr)
		} else {
			estimateFastest = lbsDirectionCyclingOut.Duration
		}
	}

	return &v1.NearbyDriverRes{
		DriverCount:     driverCount,
		EstimateFastest: estimateFastest,
	}, nil
}
