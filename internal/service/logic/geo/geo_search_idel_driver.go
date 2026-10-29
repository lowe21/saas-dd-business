package geo

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/service/dto"
)

// SearchIdleDriver 搜索空闲司机地理位置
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
	value, err := g.Redis().Do(ctx, "GEOSEARCH", constant.GeoIdleDriverKey, "FROMLONLAT", in.Longitude, in.Latitude, "BYRADIUS", in.Radius, "KM", "ASC", "WITHDIST")
	if err != nil {
		return
	}

	data := value.Vars()

	list := make([]*dto.GeoSearchIdleDriverItem, 0, len(data))
	for _, item := range data {
		fields := item.Strings()
		if len(fields) != 2 {
			continue
		}
		if !gstr.IsNumeric(fields[1]) {
			continue
		}
		list = append(list, &dto.GeoSearchIdleDriverItem{
			DriverID: fields[0],
			Distance: gconv.Float64(fields[1]),
		})
	}

	return &dto.GeoSearchIdleDriverOut{
		List: list,
	}, nil
}
