package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type (
	AdminSMSLoginReq struct {
		g.Meta      `method:"post" path:"/admin/sms/login" tags:"公开" summary:"管理员短信登录"`
		PhoneNumber string `json:"phoneNumber" valid:"required|phone-loose"  description:"手机号码"`
		SMSCode     string `json:"smsCode"     valid:"required|max-length:6" description:"短信验证码"`
	}
	AdminSMSLoginRes struct {
		Token      string `json:"token"      description:"令牌"`
		Expires    string `json:"expires"    description:"到期时间"`
		SessionKey string `json:"sessionKey" description:"会话密钥"`
	}
)
