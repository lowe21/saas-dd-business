package constant

const (
	GeoIdleDriverKey       = "geo:idle:driver"
	GeoIdleDriverRadius    = 5
	LbsParseCoordinatesKey = "lbs:parse:coordinates"
	LbsDirectionCyclingKey = "lbs:direction:cycling"
	LbsDirectionDrivingKey = "lbs:direction:driving"
	RegionFenceKey         = "region:fence"
)

// 路线规划策略
const (
	DirectionPolicyDefault       = "DEFAULT"        // 默认
	DirectionPolicyShortDistance = "SHORT_DISTANCE" // 距离最短
	DirectionPolicyLeastDuration = "LEAST_DURATION" // 时长最少
)

// 费用编码
const (
	FeeCodeStartingFee = "STARTING_FEE" // 起步价
	FeeCodeMileageFee  = "MILEAGE_FEE"  // 里程费
	FeeCodeDurationFee = "DURATION_FEE" // 时长费
)
