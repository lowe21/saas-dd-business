// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// AdminVerify is the golang structure of table dd_admin_verify for DAO operations like Where/Data.
type AdminVerify struct {
	g.Meta      `orm:"table:dd_admin_verify, do:true"`
	Id          any         // 自增编号
	AdminId     any         // 管理员编号
	FailedCount any         // 失败次数
	LockedAt    *gtime.Time // 锁定时间
	CreatedAt   *gtime.Time // 创建时间
	UpdatedAt   *gtime.Time // 更新时间
	Version     any         // 版本
}
