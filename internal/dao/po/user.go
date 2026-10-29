// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package po

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// User is the golang structure for table user.
type User struct {
	Id            uint64      `json:"id"             orm:"id"             ` // 自增编号
	UserId        string      `json:"user_id"        orm:"user_id"        ` // 用户编号
	PhoneNumber   string      `json:"phone_number"   orm:"phone_number"   ` // 手机号码
	Name          string      `json:"name"           orm:"name"           ` // 名称
	Gender        string      `json:"gender"         orm:"gender"         ` // 性别；MALE=男，FEMALE=女
	RegionId      string      `json:"region_id"      orm:"region_id"      ` // 区域编号
	TokenId       string      `json:"token_id"       orm:"token_id"       ` // 令牌编号
	SessionKey    string      `json:"session_key"    orm:"session_key"    ` // 会话密钥
	Status        string      `json:"status"         orm:"status"         ` // 状态；NORMAL=正常，DISABLED=已禁用
	DisableReason string      `json:"disable_reason" orm:"disable_reason" ` // 禁用原因
	CreatedAt     *gtime.Time `json:"created_at"     orm:"created_at"     ` // 创建时间
	UpdatedAt     *gtime.Time `json:"updated_at"     orm:"updated_at"     ` // 更新时间
	Version       int         `json:"version"        orm:"version"        ` // 乐观锁版本号
}
