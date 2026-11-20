// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package po

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// DriverWork is the golang structure for table driver_work.
type DriverWork struct {
	Id        uint64      `json:"id"         orm:"id"         ` // 自增编号
	DriverId  string      `json:"driver_id"  orm:"driver_id"  ` // 司机编号
	OrderId   string      `json:"order_id"   orm:"order_id"   ` // 订单编号
	RegionId  string      `json:"region_id"  orm:"region_id"  ` // 区域编号
	IsOnline  int         `json:"is_online"  orm:"is_online"  ` // 是否在线；0=否，1=是
	Status    string      `json:"status"     orm:"status"     ` // 状态；NOT_LISTENING=未听单，LISTENING=听单中，ACCEPTED=已接单，READIED=已就位，WAITING=等候中，DRIVING=行驶中，WAITING_MIDWAY=中途等候，ARRIVED=已到达
	CreatedAt *gtime.Time `json:"created_at" orm:"created_at" ` // 创建时间
	UpdatedAt *gtime.Time `json:"updated_at" orm:"updated_at" ` // 更新时间
	Version   int         `json:"version"    orm:"version"    ` // 乐观锁版本号
}
