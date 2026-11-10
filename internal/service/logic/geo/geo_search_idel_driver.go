package geo

import (
	"context"
	"math"

	"github.com/gogf/gf/v2/frame/g"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/service/dto"
)

// SearchIdleDriver 搜索空闲司机
//
// 参数:
//   - ctx: 上下文
//   - in.Longitude: 经度
//   - in.Latitude: 纬度
//   - in.Radius: 半径；单位：公里
//
// 返回:
//   - out.List: 列表
//   - err: 错误
func (*Geo) SearchIdleDriver(ctx context.Context, in *dto.GeoSearchIdleDriverIn) (out *dto.GeoSearchIdleDriverOut, err error) {
	value, err := g.Redis().Do(ctx, "GEOSEARCH", constant.GeoIdleDriverKey, "FROMLONLAT", in.Longitude, in.Latitude, "BYRADIUS", in.Radius, "KM", "ASC", "WITHDIST", "WITHCOORD")
	if err != nil {
		return
	}

	data := value.Vars()

	list := make([]*dto.GeoSearchIdleDriverItem, 0, len(data))
	for _, item := range data {
		fields := item.Vars()
		coordinates := fields[2].Vars()

		list = append(list, &dto.GeoSearchIdleDriverItem{
			DriverID:  fields[0].String(),
			Distance:  math.Ceil(fields[1].Float64()*10) / 10,
			Longitude: coordinates[0].Float64(),
			Latitude:  coordinates[1].Float64(),
		})
	}

	return &dto.GeoSearchIdleDriverOut{
		List: list,
	}, nil
}
