package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	OrderArrivedDestinationReq struct {
		g.Meta `method:"post" path:"/order/arrived/destination" auth:"true" security:"jwt" tags:"司机" summary:"到达目的地"`
		*jwt.Payload
		OrderID   string  `json:"orderID"   valid:"required"                description:"订单编号"`
		Longitude float64 `json:"longitude" valid:"required|between:73,136" description:"经度"`
		Latitude  float64 `json:"latitude"  valid:"required|between:3,54"   description:"纬度"`
	}
	OrderArrivedDestinationRes struct{}
)
