package public

import (
	"context"
	"math"
	"time"

	"github.com/gogf/gf/v2/frame/g"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/sdk/lbs"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// NearbyDriver 附近司机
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
func (p *Public) NearbyDriver(ctx context.Context, in *dto.PublicNearbyDriverIn) (out *dto.PublicNearbyDriverOut, err error) {
	geoSearchIdleDriverOut, err := service.Geo().SearchIdleDriver(ctx, &dto.GeoSearchIdleDriverIn{
		Longitude: in.Longitude,
		Latitude:  in.Latitude,
		Radius:    constant.GeoIdleDriverRadius,
	})
	if err != nil {
		return
	}

	driverCount := len(geoSearchIdleDriverOut.List)
	estimateFastest := 0

	if driverCount > 0 {
		lbsInstance, err := lbs.Instance()
		if err != nil {
			g.Log().Error(ctx, err)
		} else {
			lbsDirectionCyclingRes, err := lbsInstance.DirectionCycling(ctx, &lbs.DirectionCyclingReq{
				OriginLongitude:      geoSearchIdleDriverOut.List[0].Longitude,
				OriginLatitude:       geoSearchIdleDriverOut.List[0].Latitude,
				DestinationLongitude: in.Longitude,
				DestinationLatitude:  in.Latitude,
			})
			if err != nil {
				g.Log().Error(ctx, err)
			} else if len(lbsDirectionCyclingRes.Routes) > 0 {
				estimateFastest = int(math.Ceil(lbsDirectionCyclingRes.Routes[0].Duration / time.Minute.Seconds()))
			}
		}
	}

	return &dto.PublicNearbyDriverOut{
		DriverCount:     driverCount,
		EstimateFastest: estimateFastest,
	}, nil
}
