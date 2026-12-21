package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	RegionOptionReq struct {
		g.Meta `method:"post" path:"/region/option" auth:"true" security:"jwt" tags:"管理员" summary:"区域选项"`
		*jwt.Payload
	}
	RegionOptionRes struct {
		Option []*RegionOptionItem `json:"option" description:"选项"`
	}
	RegionOptionItem struct {
		RegionID   string `json:"regionID"   description:"区域编号"`
		RegionName string `json:"regionName" description:"区域名称"`
	}
)
