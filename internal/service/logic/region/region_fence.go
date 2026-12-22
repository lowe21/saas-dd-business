package region

import (
	"context"
	"fmt"
	"time"

	"github.com/tidwall/geojson/geometry"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcache"

	"github.com/lowe21/lxv/pkg/errcode"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// Fence 区域围栏
//
// 参数:
//   - ctx: 上下文
//   - in.RegionID: 区域编号
//
// 返回:
//   - out.Polygon: 多边形
//   - err: 错误
func (r *Region) Fence(ctx context.Context, in *dto.RegionFenceIn) (out *dto.RegionFenceOut, err error) {
	regionInfoOut, err := service.Region().Info(ctx, &dto.RegionInfoIn{
		RegionID: in.RegionID,
	})
	if err != nil {
		return
	}

	key := fmt.Sprintf(constant.RegionFenceKeyFormat, g.Server().GetName(), in.RegionID, regionInfoOut.Version)

	value, err := gcache.GetOrSetFuncLock(ctx, key, func(ctx context.Context) (value any, err error) {
		if regionInfoOut.RegionFence == "" {
			value = &dto.RegionFenceOut{
				Polygon: geometry.NewPoly(nil, nil, nil),
			}
			return
		}

		geoJSON := &dto.RegionFenceGeoJSON{}
		if err = gjson.Unmarshal([]byte(regionInfoOut.RegionFence), geoJSON); err != nil {
			return
		}
		if geoJSON.Type != "Polygon" {
			err = errcode.New(errcode.ErrValidationFailed, "当前区域围栏设置错误")
			return
		}

		exterior := make([]geometry.Point, 0)
		if len(geoJSON.Coordinates) > 0 {
			for _, coordinate := range geoJSON.Coordinates[0] {
				if len(coordinate) != 2 {
					err = errcode.New(errcode.ErrValidationFailed, "当前区域围栏坐标格式错误")
					return
				}
				exterior = append(exterior, geometry.Point{
					X: coordinate[0],
					Y: coordinate[1],
				})
			}
			if len(exterior) > 0 && (len(exterior) < 4 || exterior[0] != exterior[len(exterior)-1]) {
				err = errcode.New(errcode.ErrValidationFailed, "当前区域围栏设置错误")
				return
			}
		}

		holes := make([][]geometry.Point, 0)
		if len(exterior) > 0 && len(geoJSON.Coordinates) > 1 {
			for _, coordinates := range geoJSON.Coordinates[1:] {
				hole := make([]geometry.Point, len(coordinates))
				for i, coordinate := range coordinates {
					if len(coordinate) != 2 {
						err = errcode.New(errcode.ErrValidationFailed, "当前区域围栏坐标格式错误")
						return
					}
					hole[i] = geometry.Point{
						X: coordinate[0],
						Y: coordinate[1],
					}
				}
				if len(hole) > 0 {
					if len(hole) < 4 || hole[0] != hole[len(hole)-1] {
						err = errcode.New(errcode.ErrValidationFailed, "当前区域围栏设置错误")
						return
					}
					holes = append(holes, hole)
				}
			}
		}

		return &dto.RegionFenceOut{
			Polygon: geometry.NewPoly(exterior, holes, nil),
		}, nil
	}, time.Hour)
	if err != nil {
		return
	}

	return value.Val().(*dto.RegionFenceOut), nil
}
