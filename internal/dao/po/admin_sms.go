// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package po

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// AdminSms is the golang structure for table admin_sms.
type AdminSms struct {
	Id        uint64      `json:"id"         orm:"id"         ` // 自增编号
	AdminId   string      `json:"admin_id"   orm:"admin_id"   ` // 管理员编号
	SmsCode   string      `json:"sms_code"   orm:"sms_code"   ` // 短信验证码
	SentAt    *gtime.Time `json:"sent_at"    orm:"sent_at"    ` // 发送时间
	ExpiredAt *gtime.Time `json:"expired_at" orm:"expired_at" ` // 到期时间
	CreatedAt *gtime.Time `json:"created_at" orm:"created_at" ` // 创建时间
	UpdatedAt *gtime.Time `json:"updated_at" orm:"updated_at" ` // 更新时间
	Version   int         `json:"version"    orm:"version"    ` // 版本
}
