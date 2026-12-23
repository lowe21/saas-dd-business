package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	RegionLocationReq struct {
		g.Meta `method:"post" path:"/region/location" auth:"true" security:"jwt" tags:"司机" summary:"区域定位"`
		*jwt.Payload
		Longitude float64 `json:"longitude" valid:"required|between:73,136" description:"经度"`
		Latitude  float64 `json:"latitude"  valid:"required|between:3,54"   description:"纬度"`
	}
	RegionLocationRes struct {
		RegionID   string `json:"regionID"   description:"区域编号"`
		RegionName string `json:"regionName" description:"区域名称"`
	}
)
