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
	RegionInfoIn struct {
		RegionID string // 区域编号
	}
	RegionInfoOut struct {
		RegionCode  string // 区域编码
		RegionName  string // 区域名称
		RegionFence string // 区域围栏
		ModeID      string // 模式编号
		Status      bool   // 状态；true=启用，false=禁用
		Sort        int    // 排序
		Version     int    // 版本
	}
)

type (
	RegionInfoByRegionCodeIn struct {
		RegionCode string // 区域编码
	}
	RegionInfoByRegionCodeOut struct {
		RegionID    string // 区域编号
		RegionName  string // 区域名称
		RegionFence string // 区域围栏
		ModeID      string // 模式编号
		Status      bool   // 状态；true=启用，false=禁用
		Sort        int    // 排序
		Version     int    // 版本
	}
)

type (
	RegionLocationIn struct {
		RegionID  string  // 区域编号
		Longitude float64 // 经度
		Latitude  float64 // 纬度
	}
	RegionLocationOut struct {
		RegionID   string // 区域编号
		RegionName string // 区域名称
		ModeID     string // 模式编号
	}
)

type (
	RegionOptionIn  struct{}
	RegionOptionOut struct {
		Option []*RegionOptionItem // 选项
	}
	RegionOptionItem struct {
		RegionID   string // 区域编号
		RegionName string // 区域名称
	}
)

type (
	RegionOptionByDriverIn  struct{}
	RegionOptionByDriverOut struct {
		Option []*RegionOptionItem // 选项
	}
)
