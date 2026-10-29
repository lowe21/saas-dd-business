package public

import (
	"context"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// NearbyDriver 附近司机
//
// 参数:
//   - ctx: 上下文
//   - in.DriverID: 司机编号
//
// 返回:
//   - out: 无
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

	return &dto.PublicNearbyDriverOut{
		DriverCount: len(geoSearchIdleDriverOut.List),
	}, nil
}
