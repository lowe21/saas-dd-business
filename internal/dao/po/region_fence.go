// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package po

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// RegionFence is the golang structure for table region_fence.
type RegionFence struct {
	Id        uint64      `json:"id"         orm:"id"         ` // 自增编号
	RegionId  string      `json:"region_id"  orm:"region_id"  ` // 区域编号
	Boundary  string      `json:"boundary"   orm:"boundary"   ` // 边界
	CreatedAt *gtime.Time `json:"created_at" orm:"created_at" ` // 创建时间
	UpdatedAt *gtime.Time `json:"updated_at" orm:"updated_at" ` // 更新时间
	Version   int         `json:"version"    orm:"version"    ` // 乐观锁版本号
}
