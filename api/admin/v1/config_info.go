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
		Region            *Region             `json:"region"            description:"区域"`
		OrderMode         *OrderMode          `json:"orderMode"         description:"订单模式"`
		DriverEmployments []*DriverEmployment `json:"driverEmployments" description:"司机用工"`
	}
)
