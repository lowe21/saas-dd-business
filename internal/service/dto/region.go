package dto

import (
	"github.com/tidwall/geojson/geometry"
)

type (
	RegionFenceIn struct {
		RegionID string // 区域编号
	}
	RegionFenceOut struct {
		Polygon *geometry.Poly // 多边形
	}
	RegionFenceGeoJSON struct {
		Type        string        // 几何类型
		Coordinates [][][]float64 // 坐标
	}
)

type (
	RegionLocationIn struct {
		Longitude float64 // 经度
		Latitude  float64 // 纬度
	}
	RegionLocationOut struct {
		RegionID string // 区域编号
	}
)
