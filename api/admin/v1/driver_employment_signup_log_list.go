package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	DriverEmploymentSignupLogListReq struct {
		g.Meta `method:"post" path:"/driver/employment/signup/log/list" auth:"true" security:"jwt" tags:"管理员" summary:"司机用工签约日志列表"`
		*jwt.Payload
		DriverID string `json:"driverID" valid:"required"     description:"司机编号"`
		RegionID string `json:"regionID" valid:"required"     description:"区域编号"`
		PageNo   int    `json:"pageNo"   valid:"min:1"        description:"页码" default:"1"`
		PageSize int    `json:"pageSize" valid:"between:1,50" description:"每页条数" default:"10"`
	}
	DriverEmploymentSignupLogListRes struct {
		List       []*DriverEmploymentSignupLogItem `json:"list"       description:"列表"`
		TotalCount int                              `json:"totalCount" description:"总数"`
	}
	DriverEmploymentSignupLogItem struct {
		OperatorID   string `json:"operatorID"   description:"操作人编号"`
		OperatorType string `json:"operatorType" description:"操作人类型；DRIVER=司机，ADMIN=管理员"`
		Content      string `json:"content"      description:"内容"`
		CreatedAt    string `json:"createdAt"    description:"创建时间"`
	}
)
