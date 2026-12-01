package geo

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// SetIdleDriver 设置空闲司机
//
// 参数:
//   - ctx: 上下文
//   - in.DriverID: 司机编号
//   - in.RegionID: 区域编号
//   - in.Longitude: 经度
//   - in.Latitude: 纬度
//
// 返回:
//   - out: 无
//   - err: 错误
func (*Geo) SetIdleDriver(ctx context.Context, in *dto.GeoSetIdleDriverIn) (out *dto.GeoSetIdleDriverOut, err error) {
	regionLocationOut, err := service.Region().Location(ctx, &dto.RegionLocationIn{
		RegionID:  in.RegionID,
		Longitude: in.Longitude,
		Latitude:  in.Latitude,
	})
	if err != nil {
		return
	}

	key := g.Server().GetName() + ":" + constant.GeoIdleDriverKey + ":" + regionLocationOut.RegionID

	if _, err = g.Redis().Do(ctx, "GEOADD", key, in.Longitude, in.Latitude, in.DriverID); err != nil {
		return
	}

	return &dto.GeoSetIdleDriverOut{}, nil
}
