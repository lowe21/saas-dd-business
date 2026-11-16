package lbs

type (
	DirectionCyclingParam struct {
		OriginLongitude      float64 // 出发地经度
		OriginLatitude       float64 // 出发地纬度
		DestinationLongitude float64 // 目的地经度
		DestinationLatitude  float64 // 目的地纬度
	}
	DirectionCyclingResult struct {
		Routes []*DirectionCyclingRoute // 路线
	}
	DirectionCyclingRoute struct {
		Distance float64                 // 路线距离；单位：公里
		Duration int                     // 路线时长；单位：分钟
		Steps    []*DirectionCyclingStep // 路段
	}
	DirectionCyclingStep struct {
		Distance int                      // 路段距离，单位：米
		Polyline []*DirectionCyclingPoint // 线段
	}
	DirectionCyclingPoint struct {
		Longitude float64 // 经度
		Latitude  float64 // 纬度
	}
)

type (
	DirectionDrivingParam struct {
		OriginLongitude      float64 // 出发地经度
		OriginLatitude       float64 // 出发地纬度
		DestinationLongitude float64 // 目的地经度
		DestinationLatitude  float64 // 目的地纬度
		Policy               string  // 策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时长最少
	}
	DirectionDrivingResult struct {
		Routes []*DirectionDrivingRoute // 路线
	}
	DirectionDrivingRoute struct {
		Distance float64                 // 路线距离；单位：公里
		Duration int                     // 路线时长；单位：分钟
		Steps    []*DirectionDrivingStep // 路段
	}
	DirectionDrivingStep struct {
		Distance int                      // 路段距离，单位：米
		Duration int                      // 路段时长，单位：秒
		Polyline []*DirectionDrivingPoint // 线段
	}
	DirectionDrivingPoint struct {
		Longitude float64 // 经度
		Latitude  float64 // 纬度
	}
)

type (
	ParseCoordinatesParam struct {
		Longitude float64 // 经度
		Latitude  float64 // 纬度
	}
	ParseCoordinatesResult struct {
		AdCode  string // 行政区划编码
		Address string // 地址
	}
)
