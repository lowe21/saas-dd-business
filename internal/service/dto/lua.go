package dto

import (
	"time"
)

type (
	LuaLocationInfoIn struct {
		Key string // 键
	}
	LuaLocationInfoOut struct {
		Longitude float64 // 经度
		Latitude  float64 // 纬度
	}
)

type (
	LuaLocationReportIn struct {
		Key       string        // 键
		DriverID  string        // 司机编号
		Longitude float64       // 经度
		Latitude  float64       // 纬度
		Timestamp int64         // 时间戳；单位：毫秒
		MaxFuture time.Duration // 最大未来时间偏差
		TTL       time.Duration // 有效期
	}
	LuaLocationReportOut struct{}
)
