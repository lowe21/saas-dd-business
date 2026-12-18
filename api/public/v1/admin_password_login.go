package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type (
	AdminPasswordLoginReq struct {
		g.Meta      `method:"post" path:"/admin/password/login" tags:"公开" summary:"管理员密码登录"`
		PhoneNumber string `json:"phoneNumber" valid:"required|phone-loose" description:"手机号码"`
		Password    string `json:"password"    valid:"required|password"    description:"密码"`
	}
	AdminPasswordLoginRes struct {
		Token      string `json:"token"      description:"令牌"`
		Expires    string `json:"expires"    description:"到期时间"`
		SessionKey string `json:"sessionKey" description:"会话密钥"`
	}
)
