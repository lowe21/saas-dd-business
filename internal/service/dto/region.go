package dto

import (
	"github.com/tidwall/geojson/geometry"

	"github.com/gogf/gf/v2/os/gtime"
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
	RegionInfoIn struct {
		RegionID string // 区域编号
	}
	RegionInfoOut struct {
		RegionCode  string      // 区域编码
		RegionName  string      // 区域名称
		RegionFence string      // 区域围栏
		RuleID      string      // 规则编号
		Status      bool        // 状态；true=启用，false=禁用
		Sort        int         // 排序
		CreatedAt   *gtime.Time // 创建时间
		UpdatedAt   *gtime.Time // 更新时间
		Version     int         // 乐观锁版本号
	}
)

type (
	RegionInfoByRegionCodeIn struct {
		RegionCode string // 区域编码
	}
	RegionInfoByRegionCodeOut struct {
		RegionID    string      // 区域编号
		RegionName  string      // 区域名称
		RegionFence string      // 区域围栏
		RuleID      string      // 规则编号
		Status      bool        // 状态；true=启用，false=禁用
		Sort        int         // 排序
		CreatedAt   *gtime.Time // 创建时间
		UpdatedAt   *gtime.Time // 更新时间
		Version     int         // 乐观锁版本号
	}
)

type (
	RegionLocationIn struct {
		Longitude float64 // 经度
		Latitude  float64 // 纬度
	}
	RegionLocationOut struct {
		RegionID string // 区域编号
		RuleID   string // 规则编号
	}
)
