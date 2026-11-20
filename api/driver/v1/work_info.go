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
		OrderID  string `json:"orderID"  description:"订单编号"`
		RegionID string `json:"regionID" description:"区域编号"`
		IsOnline bool   `json:"isOnline" description:"是否在线"`
		Status   string `json:"status"   description:"状态；NOT_LISTENING=未听单，LISTENING=听单中，ACCEPTED=已接单，READIED=已就位，WAITING=等候中，DRIVING=行驶中，WAITING_MIDWAY=中途等候，ARRIVED=已到达"`
	}
)
