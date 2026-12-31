package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	DriverInfoReq struct {
		g.Meta `method:"post" path:"/driver/info" auth:"true" security:"jwt" tags:"管理员" summary:"司机信息"`
		*jwt.Payload
		DriverID string `json:"driverID" valid:"required" description:"司机编号"`
	}
	DriverInfoRes struct {
		PhoneNumber   string  `json:"phoneNumber"   description:"手机号码"`
		Name          string  `json:"name"          description:"名称"`
		Gender        string  `json:"gender"        description:"性别；MALE=男，FEMALE=女"`
		Address       string  `json:"address"       description:"住址"`
		Rate          float64 `json:"rate"          description:"评分"`
		ServiceCount  int     `json:"serviceCount"  description:"服务次数"`
		Status        string  `json:"status"        description:"状态；UNJOINED=未入驻，NORMAL=正常，DISABLED=已禁用"`
		DisableReason string  `json:"disableReason" description:"禁用原因"`
	}
)
