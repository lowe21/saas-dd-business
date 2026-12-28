package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	OrderTrackListReq struct {
		g.Meta `method:"post" path:"/order/track/list" auth:"true" security:"jwt" tags:"管理员" summary:"订单轨迹列表"`
		*jwt.Payload
		OrderID  string `json:"orderID"  valid:"required"     description:"订单编号"`
		PageNo   int    `json:"pageNo"   valid:"min:1"        description:"页码" default:"1"`
		PageSize int    `json:"pageSize" valid:"between:1,50" description:"每页条数" default:"10"`
	}
	OrderTrackListRes struct {
		List       []*OrderTrackItem `json:"list"       description:"列表"`
		TotalCount int               `json:"totalCount" description:"总数"`
	}
	OrderTrackItem struct {
		Longitude float64 `json:"longitude" description:"经度"`
		Latitude  float64 `json:"latitude"  description:"纬度"`
		Distance  float64 `json:"distance"  description:"距离；单位：米"`
		Timestamp int64   `json:"timestamp" description:"时间戳；单位：毫秒"`
	}
)
