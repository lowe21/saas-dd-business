package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	LocationReportReq struct {
		g.Meta `method:"post" path:"/location/report" auth:"true" security:"jwt" tags:"司机" summary:"位置上报"`
		*jwt.Payload
		Longitude float64 `json:"longitude" valid:"required|between:73,136" description:"经度"`
		Latitude  float64 `json:"latitude"  valid:"required|between:3,54"   description:"纬度"`
		Timestamp int64   `json:"timestamp" valid:"required|min:1"          description:"时间戳；单位：毫秒"`
	}
	LocationReportRes struct{}
)
