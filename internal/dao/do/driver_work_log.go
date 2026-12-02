// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// DriverWorkLog is the golang structure of table dd_driver_work_log for DAO operations like Where/Data.
type DriverWorkLog struct {
	g.Meta    `orm:"table:dd_driver_work_log, do:true"`
	Id        any         // 自增编号
	DriverId  any         // 司机编号
	Longitude any         // 经度
	Latitude  any         // 纬度
	Status    any         // 状态；0=关闭，1=开启
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
	Version   any         // 版本
}
