package dto

type (
	PublicNearbyDriverIn struct {
		Longitude float64 // 经度
		Latitude  float64 // 纬度
	}
	PublicNearbyDriverOut struct {
		DriverCount     int // 司机数量
		EstimateFastest int // 预计最快；单位：分钟
	}
)
