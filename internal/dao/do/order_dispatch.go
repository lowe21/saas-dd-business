// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderDispatch is the golang structure of table dd_order_dispatch for DAO operations like Where/Data.
type OrderDispatch struct {
	g.Meta         `orm:"table:dd_order_dispatch, do:true"`
	Id             any         // 自增编号
	OrderId        any         // 订单编号
	DispatchPolicy any         // 派单策略；SYSTEM=系统派单，MIXED=混合派单，GRAB=抢单
	Round          any         // 轮次
	NextAt         *gtime.Time // 下次时间
	DeadlineAt     *gtime.Time // 截止时间
	CreatedAt      *gtime.Time // 创建时间
	UpdatedAt      *gtime.Time // 更新时间
	Version        any         // 乐观锁版本号
}
