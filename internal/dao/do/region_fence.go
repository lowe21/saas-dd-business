// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// RegionFence is the golang structure of table dd_region_fence for DAO operations like Where/Data.
type RegionFence struct {
	g.Meta    `orm:"table:dd_region_fence, do:true"`
	Id        any         // 自增编号
	RegionId  any         // 区域编号
	Boundary  any         // 边界
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
	Version   any         // 乐观锁版本号
}
