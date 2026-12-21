package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	RegionInfoReq struct {
		g.Meta `method:"post" path:"/region/info" auth:"true" security:"jwt" tags:"管理员" summary:"区域信息"`
		*jwt.Payload
		RegionID string `json:"regionID" valid:"required" description:"区域编号"`
	}
	RegionInfoRes struct {
		RegionCode  string              `json:"regionCode"  description:"区域编码"`
		RegionName  string              `json:"regionName"  description:"区域名称"`
		RegionFence *RegionFenceGeoJSON `json:"regionFence" description:"区域围栏；格式：GeoJSON"`
		Status      bool                `json:"status"      description:"状态；true=启用，false=禁用"`
		Sort        int                 `json:"sort"        description:"排序"`
	}
)
