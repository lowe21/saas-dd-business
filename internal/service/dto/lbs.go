package dto

type (
	LBSDirectionCyclingIn struct {
		OriginLongitude      float64 // 出发地经度
		OriginLatitude       float64 // 出发地纬度
		DestinationLongitude float64 // 目的地经度
		DestinationLatitude  float64 // 目的地纬度
	}
	LBSDirectionCyclingOut struct {
		Distance float64                    // 距离；单位：公里
		Duration int                        // 时长；单位：分钟
		Steps    []*LBSDirectionCyclingStep // 路段
	}
	LBSDirectionCyclingStep struct {
		Distance int                         // 路段距离，单位：米
		Polyline []*LBSDirectionCyclingPoint // 线段
	}
	LBSDirectionCyclingPoint struct {
		Longitude float64 // 经度
		Latitude  float64 // 纬度
	}
)

type (
	LBSDirectionDrivingIn struct {
		OriginLongitude      float64 // 出发地经度
		OriginLatitude       float64 // 出发地纬度
		DestinationLongitude float64 // 目的地经度
		DestinationLatitude  float64 // 目的地纬度
		Policy               string  // 策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
	}
	LBSDirectionDrivingOut struct {
		Distance float64                    // 距离；单位：公里
		Duration int                        // 时长；单位：分钟
		Steps    []*LBSDirectionDrivingStep // 路段
	}
	LBSDirectionDrivingStep struct {
		Distance int                         // 路段距离，单位：米
		Duration int                         // 路段时长，单位：秒
		Polyline []*LBSDirectionDrivingPoint // 线段
	}
	LBSDirectionDrivingPoint struct {
		Longitude float64 // 经度
		Latitude  float64 // 纬度
	}
)

type (
	LBSParseCoordinatesIn struct {
		Longitude float64 // 经度
		Latitude  float64 // 纬度
	}
	LBSParseCoordinatesOut struct {
		AdCode  string // 行政区划编码
		Address string // 地址
	}
)
