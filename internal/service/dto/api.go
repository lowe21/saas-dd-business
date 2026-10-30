package dto

type (
	APIPublicNearbyDriverIn struct {
		Longitude float64 // 经度
		Latitude  float64 // 纬度
	}
	APIPublicNearbyDriverOut struct {
		DriverCount     int     // 司机数量
		EstimateFastest float64 // 预计最快；单位：分钟
	}
)

type (
	APIPublicOrderEstimateIn struct {
		OriginAddress        string  // 出发地
		OriginLongitude      float64 // 出发地经度
		OriginLatitude       float64 // 出发地纬度
		DestinationAddress   string  // 目的地
		DestinationLongitude float64 // 目的地经度
		DestinationLatitude  float64 // 目的地纬度
	}
	APIPublicOrderEstimateOut struct {
		EstimateMileage  float64                         // 预估里程；单位：公里
		EstimateDuration int                             // 预估时长；单位：分钟
		EstimateDetails  []*APIPublicOrderEstimateDetail // 预估明细
		EstimateAmount   string                          // 预估金额；单位：元
	}
	APIPublicOrderEstimateDetail struct {
		FeeCode     string // 费用编码
		FeeName     string // 费用名称
		FeeDescribe string // 费用描述
		FeeAmount   string // 费用金额；单位：元
	}
)
