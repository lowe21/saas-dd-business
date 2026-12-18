// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package po

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Admin is the golang structure for table admin.
type Admin struct {
	Id            uint64      `json:"id"             orm:"id"             ` // 自增编号
	AdminId       string      `json:"admin_id"       orm:"admin_id"       ` // 管理员编号
	PhoneNumber   string      `json:"phone_number"   orm:"phone_number"   ` // 手机号码
	Name          string      `json:"name"           orm:"name"           ` // 名称
	Password      string      `json:"password"       orm:"password"       ` // 密码
	Ip            string      `json:"ip"             orm:"ip"             ` // IP地址
	TokenId       string      `json:"token_id"       orm:"token_id"       ` // 令牌编号
	SessionKey    string      `json:"session_key"    orm:"session_key"    ` // 会话密钥
	IsRoot        int         `json:"is_root"        orm:"is_root"        ` // 是否为超级管理员；0=否，1=是
	Status        string      `json:"status"         orm:"status"         ` // 状态；NORMAL=正常，DISABLED=已禁用
	DisableReason string      `json:"disable_reason" orm:"disable_reason" ` // 禁用原因
	CreatedAt     *gtime.Time `json:"created_at"     orm:"created_at"     ` // 创建时间
	UpdatedAt     *gtime.Time `json:"updated_at"     orm:"updated_at"     ` // 更新时间
	Version       int         `json:"version"        orm:"version"        ` // 版本
}
