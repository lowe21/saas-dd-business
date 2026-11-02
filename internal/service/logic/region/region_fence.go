package region

import (
	"context"
	"fmt"
	"time"

	"github.com/tidwall/geojson/geometry"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/os/gcache"

	"github.com/lowe21/lxv/pkg/errcode"
	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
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
	regionEntity, err := model.FindOne[po.Region](ctx, dao.Region, model.WithUK(
		dao.Region.RegionId, in.RegionID,
	))
	if err != nil {
		return
	}
	if regionEntity == nil {
		err = errcode.New(errcode.ErrValidationFailed, "区域围栏不存在")
		return
	}

	value, err := gcache.GetOrSetFuncLock(ctx, fmt.Sprintf("%s:%s:%d", constant.RegionFenceKey, regionEntity.RegionId, regionEntity.Version), func(ctx context.Context) (value any, err error) {
		if regionEntity.RegionFence == "" {
			return &dto.RegionFenceOut{
				Polygon: geometry.NewPoly(nil, nil, nil),
			}, nil
		}

		geoJSON := &dto.RegionFenceGeoJSON{}
		if err = gjson.Unmarshal([]byte(regionEntity.RegionFence), geoJSON); err != nil {
			return
		}
		if geoJSON.Type != "Polygon" {
			err = errcode.New(errcode.ErrValidationFailed, "区域围栏无效")
			return
		}

		exterior := make([]geometry.Point, 0)
		if len(geoJSON.Coordinates) > 0 {
			for _, coordinate := range geoJSON.Coordinates[0] {
				if len(coordinate) != 2 {
					continue
				}
				exterior = append(exterior, geometry.Point{
					X: coordinate[0],
					Y: coordinate[1],
				})
			}
		}

		holes := make([][]geometry.Point, 0)
		if len(geoJSON.Coordinates) > 1 {
			for _, coordinates := range geoJSON.Coordinates[1:] {
				hole := make([]geometry.Point, 0, len(coordinates))
				for _, coordinate := range coordinates {
					if len(coordinate) != 2 {
						continue
					}
					hole = append(hole, geometry.Point{
						X: coordinate[0],
						Y: coordinate[1],
					})
				}
				if len(hole) > 0 {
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
