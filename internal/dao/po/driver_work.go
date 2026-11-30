// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package po

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// DriverWork is the golang structure for table driver_work.
type DriverWork struct {
	Id          uint64      `json:"id"           orm:"id"           ` // 自增编号
	DriverId    string      `json:"driver_id"    orm:"driver_id"    ` // 司机编号
	OrderId     string      `json:"order_id"     orm:"order_id"     ` // 订单编号
	RegionId    string      `json:"region_id"    orm:"region_id"    ` // 区域编号
	IsOnline    int         `json:"is_online"    orm:"is_online"    ` // 是否在线；0=否，1=是
	IsListening int         `json:"is_listening" orm:"is_listening" ` // 是否听单；0=否，1=是
	Status      string      `json:"status"       orm:"status"       ` // 状态；IDLE=空闲，WAITING_ACCEPT=等待接单，ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=已到达出发地，WAITING=等候中，DRIVING=行驶中，WAITING_MIDWAY=中途等候，ARRIVED_DESTINATION=已到达目的地
	CreatedAt   *gtime.Time `json:"created_at"   orm:"created_at"   ` // 创建时间
	UpdatedAt   *gtime.Time `json:"updated_at"   orm:"updated_at"   ` // 更新时间
	Version     int         `json:"version"      orm:"version"      ` // 乐观锁版本号
}
