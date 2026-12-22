package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	ConfigListReq struct {
		g.Meta `method:"post" path:"/config/list" auth:"true" security:"jwt" tags:"管理员" summary:"配置列表"`
		*jwt.Payload
		PageNo   int `json:"pageNo"   valid:"min:1"        description:"页码" default:"1"`
		PageSize int `json:"pageSize" valid:"between:1,50" description:"每页条数" default:"10"`
	}
	ConfigListRes struct {
		List       []*ConfigItem `json:"list"       description:"列表"`
		TotalCount int           `json:"totalCount" description:"总数"`
	}
	ConfigItem struct {
		RegionID   string `json:"regionID"   description:"区域编号"`
		RegionName string `json:"regionName" description:"区域名称"`
		Status     bool   `json:"status"     description:"状态；true=启用，false=禁用"`
		Sort       int    `json:"sort"       description:"排序"`
		CreatedAt  string `json:"createdAt"  description:"创建时间"`
	}
)
