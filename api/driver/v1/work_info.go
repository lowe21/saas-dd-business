package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	WorkInfoReq struct {
		g.Meta `method:"post" path:"/work/info" auth:"true" security:"jwt" tags:"司机" summary:"工作信息"`
		*jwt.Payload
	}
	WorkInfoRes struct {
		OrderID     string `json:"orderID"     description:"订单编号"`
		RegionID    string `json:"regionID"    description:"区域编号"`
		IsOnline    bool   `json:"isOnline"    description:"是否在线"`
		IsListening bool   `json:"isListening" description:"是否听单"`
		Status      string `json:"status"      description:"状态；IDLE=空闲，WAITING_ACCEPT=等待接单，ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=已到达出发地，WAITING=等候中，DRIVING=行驶中，WAITING_MIDWAY=中途等候，ARRIVED_DESTINATION=已到达目的地"`
	}
)
