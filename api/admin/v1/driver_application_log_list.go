package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	DriverApplicationLogListReq struct {
		g.Meta `method:"post" path:"/driver/application/log/list" auth:"true" security:"jwt" tags:"管理员" summary:"司机入驻申请日志列表"`
		*jwt.Payload
		ApplicationID string `json:"applicationID" valid:"required" description:"申请编号"`
	}
	DriverApplicationLogListRes struct {
		List []*DriverApplicationLogItem `json:"list" description:"列表"`
	}
	DriverApplicationLogItem struct {
		OperatorID   string `json:"operatorID"   description:"操作人编号"`
		OperatorType string `json:"operatorType" description:"操作人类型；DRIVER=司机，ADMIN=管理员"`
		OperatorName string `json:"operatorName" description:"操作人名称"`
		Title        string `json:"title"        description:"标题"`
		Content      string `json:"content"      description:"内容"`
		CreatedAt    string `json:"createdAt"    description:"创建时间"`
	}
)
