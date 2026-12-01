// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderWaiting is the golang structure of table dd_order_waiting for DAO operations like Where/Data.
type OrderWaiting struct {
	g.Meta    `orm:"table:dd_order_waiting, do:true"`
	Id        any         // 自增编号
	OrderId   any         // 订单编号
	Type      any         // 类型；STARTED=开始等候，ENDED=结束等候
	Status    any         // 状态；WAITING=等候中，WAITING_MIDWAY=中途等候
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
}
