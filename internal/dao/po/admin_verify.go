// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package po

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// AdminVerify is the golang structure for table admin_verify.
type AdminVerify struct {
	Id          uint64      `json:"id"           orm:"id"           ` // 自增编号
	AdminId     string      `json:"admin_id"     orm:"admin_id"     ` // 管理员编号
	FailedCount int         `json:"failed_count" orm:"failed_count" ` // 失败次数
	LockedAt    *gtime.Time `json:"locked_at"    orm:"locked_at"    ` // 锁定时间
	CreatedAt   *gtime.Time `json:"created_at"   orm:"created_at"   ` // 创建时间
	UpdatedAt   *gtime.Time `json:"updated_at"   orm:"updated_at"   ` // 更新时间
	Version     int         `json:"version"      orm:"version"      ` // 版本
}
