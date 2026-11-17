package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	BasicInfoReq struct {
		g.Meta `method:"post" path:"/basic/info" auth:"true" security:"jwt" tags:"用户" summary:"基本信息"`
		*jwt.Payload
	}
	BasicInfoRes struct {
		PhoneNumber string `json:"phoneNumber" description:"手机号码"`
		Name        string `json:"name"        description:"名称"`
		Gender      string `json:"gender"      description:"性别；MALE=男，FEMALE=女"`
	}
)
