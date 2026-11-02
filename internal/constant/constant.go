package constant

const (
	GeoIdleDriverKey       = "geo:idle:driver"
	GeoIdleDriverRadius    = 5
	LbsParseCoordsKey      = "lbs:parse:coords"
	LbsDirectionCyclingKey = "lbs:direction:cycling"
	RegionFenceKey         = "region:fence"
)

// 路线规划策略
const (
	DirectionPolicyDefault       = "DEFAULT"        // 默认
	DirectionPolicyShortDistance = "SHORT_DISTANCE" // 距离最短
	DirectionPolicyLeastDuration = "LEAST_DURATION" // 时长最少
)
