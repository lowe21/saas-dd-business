// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// DriverWork is the golang structure of table dd_driver_work for DAO operations like Where/Data.
type DriverWork struct {
	g.Meta      `orm:"table:dd_driver_work, do:true"`
	Id          any         // 自增编号
	DriverId    any         // 司机编号
	OrderId     any         // 订单编号
	RegionId    any         // 区域编号
	IsOnline    any         // 是否在线；0=否，1=是
	IsListening any         // 是否听单；0=否，1=是
	Status      any         // 状态；IDLE=空闲，WAITING_ACCEPT=等待接单，ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=已到达出发地，WAITING=等候中，DRIVING=行驶中，WAITING_MIDWAY=中途等候，ARRIVED_DESTINATION=已到达目的地
	CreatedAt   *gtime.Time // 创建时间
	UpdatedAt   *gtime.Time // 更新时间
	Version     any         // 乐观锁版本号
}
