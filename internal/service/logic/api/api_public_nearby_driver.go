package api

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// PublicNearbyDriver 附近司机
//
// 参数:
//   - ctx: 上下文
//   - in.Longitude: 经度
//   - in.Latitude: 纬度
//
// 返回:
//   - out.DriverCount: 司机数量
//   - out.EstimateFastest: 预计最快；单位：分钟
//   - err: 错误
func (a *API) PublicNearbyDriver(ctx context.Context, in *dto.APIPublicNearbyDriverIn) (out *dto.APIPublicNearbyDriverOut, err error) {
	geoSearchIdleDriverOut, err := service.Geo().SearchIdleDriver(ctx, &dto.GeoSearchIdleDriverIn{
		Longitude: in.Longitude,
		Latitude:  in.Latitude,
		Radius:    constant.GeoIdleDriverRadius,
	})
	if err != nil {
		return
	}

	driverCount := len(geoSearchIdleDriverOut.List)
	estimateFastest := float64(0)

	if driverCount > 0 {
		lbsDirectionCyclingOut, err := service.LBS().DirectionCycling(ctx, &dto.LBSDirectionCyclingIn{
			OriginLongitude:      geoSearchIdleDriverOut.List[0].Longitude,
			OriginLatitude:       geoSearchIdleDriverOut.List[0].Latitude,
			DestinationLongitude: in.Longitude,
			DestinationLatitude:  in.Latitude,
		})
		if err != nil {
			g.Log().Error(ctx, err)
		} else {
			estimateFastest = lbsDirectionCyclingOut.Duration
		}
	}

	return &dto.APIPublicNearbyDriverOut{
		DriverCount:     driverCount,
		EstimateFastest: estimateFastest,
	}, nil
}
