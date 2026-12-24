package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	ConfigEditReq struct {
		g.Meta `method:"post" path:"/config/edit" auth:"true" security:"jwt" tags:"管理员" summary:"编辑配置"`
		*jwt.Payload
		RegionID             string                        `json:"regionID"             valid:"required"                             description:"区域编号"`
		Region               *ConfigRegion                 `json:"region"               valid:"required"                             description:"区域"`
		OrderMode            *ConfigOrderMode              `json:"orderMode"            valid:"required"                             description:"订单模式"`
		DriverEmploymentList []*ConfigDriverEmploymentItem `json:"driverEmploymentList" valid:"required|length:2,2|foreach|required" description:"司机用工列表"`
	}
	ConfigEditRes struct{}
)
