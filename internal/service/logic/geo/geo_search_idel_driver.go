package geo

import (
	"context"
	"fmt"
	"math"

	"github.com/gogf/gf/v2/frame/g"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// SearchIdleDriver 搜索空闲司机
//
// 参数:
//   - ctx: 上下文
//   - in.RegionID: 区域编号
//   - in.Longitude: 经度
//   - in.Latitude: 纬度
//   - in.Radius: 半径；单位：公里
//
// 返回:
//   - out.List: 列表
//   - err: 错误
func (*Geo) SearchIdleDriver(ctx context.Context, in *dto.GeoSearchIdleDriverIn) (out *dto.GeoSearchIdleDriverOut, err error) {
	regionLocationOut, err := service.Region().Location(ctx, &dto.RegionLocationIn{
		RegionID:  in.RegionID,
		Longitude: in.Longitude,
		Latitude:  in.Latitude,
	})
	if err != nil {
		return
	}

	key := fmt.Sprintf(constant.GeoIdleDriverKeyFormat, g.Server().GetName(), regionLocationOut.RegionID)

	value, err := g.Redis().Do(ctx, "GEOSEARCH", key, "FROMLONLAT", in.Longitude, in.Latitude, "BYRADIUS", in.Radius, "KM", "ASC", "WITHDIST", "WITHCOORD")
	if err != nil {
		return
	}

	data := value.Vars()

	list := make([]*dto.GeoSearchIdleDriverItem, len(data))
	for i, item := range data {
		values := item.Vars()
		coordinate := values[2].Vars()
		list[i] = &dto.GeoSearchIdleDriverItem{
			DriverID:  values[0].String(),
			Distance:  math.Ceil(values[1].Float64()*10) / 10,
			Longitude: coordinate[0].Float64(),
			Latitude:  coordinate[1].Float64(),
		}
	}

	return &dto.GeoSearchIdleDriverOut{
		List: list,
	}, nil
}
