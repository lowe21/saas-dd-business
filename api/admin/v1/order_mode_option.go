package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	OrderModeOptionReq struct {
		g.Meta `method:"post" path:"/order/mode/option" auth:"true" security:"jwt" tags:"管理员" summary:"订单模式选项"`
		*jwt.Payload
		RegionID string `json:"regionID" valid:"required" description:"区域编号"`
	}
	OrderModeOptionRes struct {
		Option []*OrderModeOptionItem `json:"option" description:"选项"`
	}
	OrderModeOptionItem struct {
		ModeID   string `json:"modeID"   description:"模式编号"`
		ModeName string `json:"modeName" description:"模式名称"`
	}
)
