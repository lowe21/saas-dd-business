// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// AdminSms is the golang structure of table dd_admin_sms for DAO operations like Where/Data.
type AdminSms struct {
	g.Meta    `orm:"table:dd_admin_sms, do:true"`
	Id        any         // 自增编号
	AdminId   any         // 管理员编号
	SmsCode   any         // 短信验证码
	SentAt    *gtime.Time // 发送时间
	ExpiredAt *gtime.Time // 到期时间
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
	Version   any         // 版本
}
