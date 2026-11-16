// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Cache is the golang structure of table dd_cache for DAO operations like Where/Data.
type Cache struct {
	g.Meta    `orm:"table:dd_cache, do:true"`
	Id        any         // 自增编号
	Key       any         // 键
	Value     any         // 值
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
	Version   any         // 乐观锁版本号
}
