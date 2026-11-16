package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	UrgentContactDeleteReq struct {
		g.Meta `method:"post" path:"/urgent/contact/delete" auth:"true" security:"jwt" tags:"用户" summary:"删除紧急联系人"`
		*jwt.Payload
		PhoneNumber string `json:"phoneNumber" valid:"required|phone-loose" description:"紧急联系人手机号码"`
	}
	UrgentContactDeleteRes struct{}
)
