// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderActive is the golang structure of table dd_order_active for DAO operations like Where/Data.
type OrderActive struct {
	g.Meta    `orm:"table:dd_order_active, do:true"`
	Id        any         // 自增编号
	OrderId   any         // 订单编号
	DriverId  any         // 司机编号
	Status    any         // 状态；ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=已到达出发地，WAITING=等候中，DRIVING=行驶中，WAITING_MIDWAY=中途等候，ARRIVED_DESTINATION=已到达目的地，UNPAID=未支付
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
	Version   any         // 乐观锁版本号
}
