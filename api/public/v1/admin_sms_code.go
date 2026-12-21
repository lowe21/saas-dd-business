package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type (
	AdminSMSCodeReq struct {
		g.Meta      `method:"post" path:"/admin/sms/code" tags:"公开" summary:"管理员短信验证码"`
		PhoneNumber string `json:"phoneNumber" valid:"required|phone-loose" description:"手机号码"`
	}
	AdminSMSCodeRes struct {
		Interval int `json:"interval" description:"间隔时间；单位：秒"`
	}
)
