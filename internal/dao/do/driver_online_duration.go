// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// DriverOnlineDuration is the golang structure of table dd_driver_online_duration for DAO operations like Where/Data.
type DriverOnlineDuration struct {
	g.Meta         `orm:"table:dd_driver_online_duration, do:true"`
	Id             any         // 自增编号
	DriverId       any         // 司机编号
	Date           *gtime.Time // 日期
	Hour           any         // 小时
	OnlineDuration any         // 在线时长；单位：秒
	CreatedAt      *gtime.Time // 创建时间
	UpdatedAt      *gtime.Time // 更新时间
	Version        any         // 版本
}
