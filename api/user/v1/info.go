package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	InfoReq struct {
		g.Meta `method:"post" path:"/info" auth:"true" security:"jwt" tags:"用户" summary:"信息"`
		*jwt.Payload
	}
	InfoRes struct {
		PhoneNumber string `json:"phoneNumber" description:"手机号码"`
		Name        string `json:"name"        description:"名称"`
		Gender      string `json:"gender"      description:"性别；MALE=男，FEMALE=女"`
	}
)
