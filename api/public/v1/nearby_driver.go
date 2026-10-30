package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type (
	NearbyDriverReq struct {
		g.Meta    `method:"post" path:"/nearby/driver" tags:"公开" summary:"附近司机"`
		Longitude float64 `json:"longitude" valid:"required|between:-180,180" description:"经度"`
		Latitude  float64 `json:"latitude"  valid:"required|between:-90,90"   description:"纬度"`
	}
	NearbyDriverRes struct {
		DriverCount     int     `json:"driverCount"     description:"司机数量"`
		EstimateFastest float64 `json:"estimateFastest" description:"预计最快；单位：分钟"`
	}
)
