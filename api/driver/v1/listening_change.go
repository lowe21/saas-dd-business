package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	ListeningChangeReq struct {
		g.Meta `method:"post" path:"/listening/change" auth:"true" security:"jwt" tags:"司机" summary:"听单状态变更"`
		*jwt.Payload
		Longitude float64 `json:"longitude" valid:"required|between:73,136" description:"经度"`
		Latitude  float64 `json:"latitude"  valid:"required|between:3,54"   description:"纬度"`
		Status    bool    `json:"status"    valid:"required|boolean"        description:"状态；true=开启，false=关闭"`
	}
	ListeningChangeRes struct{}
)
