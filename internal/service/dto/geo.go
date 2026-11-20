package dto

type (
	GeoRemoveIdleDriverIn struct {
		DriverID string // 司机编号
		RegionID string // 区域编号
	}
	GeoRemoveIdleDriverOut struct{}
)

type (
	GeoSearchIdleDriverIn struct {
		RegionID  string  // 区域编号
		Longitude float64 // 经度
		Latitude  float64 // 纬度
		Radius    float64 // 半径：单位：公里
	}
	GeoSearchIdleDriverOut struct {
		List []*GeoSearchIdleDriverItem // 列表
	}
	GeoSearchIdleDriverItem struct {
		DriverID  string  // 司机编号
		Distance  float64 // 距离；单位：公里
		Longitude float64 // 经度
		Latitude  float64 // 纬度
	}
)

type (
	GeoSetIdleDriverIn struct {
		DriverID  string  // 司机编号
		RegionID  string  // 区域编号
		Longitude float64 // 经度
		Latitude  float64 // 纬度
	}
	GeoSetIdleDriverOut struct{}
)
