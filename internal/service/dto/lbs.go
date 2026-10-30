package dto

type (
	LBSParseCoordsIn struct {
		Longitude float64 // 经度
		Latitude  float64 // 纬度
	}
	LBSParseCoordsOut struct {
		AdCode  string // 行政区划编码
		Address string // 地址
	}
)
