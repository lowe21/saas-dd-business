package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	ConfigInfoReq struct {
		g.Meta `method:"post" path:"/config/info" auth:"true" security:"jwt" tags:"管理员" summary:"配置信息"`
		*jwt.Payload
		RegionID string `json:"regionID" valid:"required" description:"区域编号"`
	}
	ConfigInfoRes struct {
		Region               *ConfigRegion                 `json:"region"               description:"区域"`
		OrderMode            *ConfigOrderMode              `json:"orderMode"            description:"订单模式"`
		DriverEmploymentList []*ConfigDriverEmploymentItem `json:"driverEmploymentList" description:"司机用工列表"`
	}
)
