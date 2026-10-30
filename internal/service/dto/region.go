package dto

type (
	RegionLocationIn struct {
		Longitude float64 // 经度
		Latitude  float64 // 纬度
	}
	RegionLocationOut struct {
		RegionID string // 区域编号
	}
)
