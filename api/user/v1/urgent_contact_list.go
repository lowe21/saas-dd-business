package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	UrgentContactListReq struct {
		g.Meta `method:"post" path:"/urgent/contact/list" auth:"true" security:"jwt" tags:"用户" summary:"紧急联系人列表"`
		*jwt.Payload
	}
	UrgentContactListRes struct {
		List []*UrgentContactItem `json:"list" description:"列表"`
	}
	UrgentContactItem struct {
		PhoneNumber string `json:"phoneNumber" description:"紧急联系人手机号码"`
		Name        string `json:"name"        description:"紧急联系人名称"`
	}
)
