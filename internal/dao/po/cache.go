// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package po

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Cache is the golang structure for table cache.
type Cache struct {
	Id        uint64      `json:"id"         orm:"id"         ` // 自增编号
	Key       string      `json:"key"        orm:"key"        ` // 键
	Value     string      `json:"value"      orm:"value"      ` // 值
	CreatedAt *gtime.Time `json:"created_at" orm:"created_at" ` // 创建时间
	UpdatedAt *gtime.Time `json:"updated_at" orm:"updated_at" ` // 更新时间
	Version   int         `json:"version"    orm:"version"    ` // 乐观锁版本号
}
