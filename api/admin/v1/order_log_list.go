package v1

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	OrderLogListReq struct {
		g.Meta `method:"post" path:"/order/log/list" auth:"true" security:"jwt" tags:"管理员" summary:"订单日志列表"`
		*jwt.Payload
		OrderID  string `json:"orderID"  valid:"required"     description:"订单编号"`
		PageNo   int    `json:"pageNo"   valid:"min:1"        description:"页码" default:"1"`
		PageSize int    `json:"pageSize" valid:"between:1,50" description:"每页条数" default:"10"`
	}
	OrderLogListRes struct {
		List       []*OrderLogItem `json:"list"       description:"列表"`
		TotalCount int             `json:"totalCount" description:"总数"`
	}
	OrderLogItem struct {
		OperatorID   string  `json:"operatorID"   description:"操作人编号"`
		OperatorType string  `json:"operatorType" description:"操作人类型；USER=用户，DRIVER=司机，ADMIN=管理员，SYSTEM=系统"`
		OperatorName string  `json:"operatorName" description:"操作人名称"`
		Content      string  `json:"content"      description:"内容"`
		Longitude    float64 `json:"longitude"    description:"经度"`
		Latitude     float64 `json:"latitude"     description:"纬度"`
		CreatedAt    string  `json:"createdAt"    description:"创建时间"`
	}
)
