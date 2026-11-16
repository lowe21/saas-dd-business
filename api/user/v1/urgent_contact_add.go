package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	UrgentContactAddReq struct {
		g.Meta `method:"post" path:"/urgent/contact/add" auth:"true" security:"jwt" tags:"用户" summary:"添加紧急联系人"`
		*jwt.Payload
		PhoneNumber string `json:"phoneNumber" valid:"required|phone-loose"   description:"紧急联系人手机号码"`
		Name        string `json:"name"        valid:"required|max-length:20" description:"紧急联系人名称"`
	}
	UrgentContactAddRes struct{}
)
