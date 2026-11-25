// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// DriverUrgentContact is the golang structure of table dd_driver_urgent_contact for DAO operations like Where/Data.
type DriverUrgentContact struct {
	g.Meta      `orm:"table:dd_driver_urgent_contact, do:true"`
	Id          any         // 自增编号
	DriverId    any         // 司机编号
	PhoneNumber any         // 紧急联系人手机号码
	Name        any         // 紧急联系人名称
	CreatedAt   *gtime.Time // 创建时间
	UpdatedAt   *gtime.Time // 更新时间
	Version     any         // 乐观锁版本号
}
