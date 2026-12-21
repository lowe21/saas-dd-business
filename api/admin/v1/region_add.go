package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	RegionAddReq struct {
		g.Meta `method:"post" path:"/region/add" auth:"true" security:"jwt" tags:"管理员" summary:"添加区域"`
		*jwt.Payload
		RegionCode  string              `json:"regionCode"  valid:"required|max-length:6"  description:"区域编码"`
		RegionName  string              `json:"regionName"  valid:"required|max-length:20" description:"区域名称"`
		RegionFence *RegionFenceGeoJSON `json:"regionFence" valid:"required"               description:"区域围栏；格式：GeoJSON"`
		Status      bool                `json:"status"      valid:"required|boolean"       description:"状态；true=启用，false=禁用"`
		Sort        int                 `json:"sort"        valid:"between:0,99999"        description:"排序"`
	}
	RegionAddRes struct {
		RegionID string `json:"regionID" description:"区域编号"`
	}
	RegionFenceGeoJSON struct {
		Type        string        `json:"type"        valid:"required|in:Polygon"           description:"几何类型"`
		Coordinates [][][]float64 `json:"coordinates" valid:"required|foreach|min-length:4" description:"坐标"`
	}
)
