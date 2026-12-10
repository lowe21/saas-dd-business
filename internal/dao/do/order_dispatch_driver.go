// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderDispatchDriver is the golang structure of table dd_order_dispatch_driver for DAO operations like Where/Data.
type OrderDispatchDriver struct {
	g.Meta      `orm:"table:dd_order_dispatch_driver, do:true"`
	Id          any         // 自增编号
	OrderId     any         // 订单编号
	DriverId    any         // 司机编号
	NoticeCount any         // 通知次数
	Status      any         // 状态；NOTIFIED=已通知，EXPIRED=已过期
	ExpiredAt   *gtime.Time // 过期时间
	CreatedAt   *gtime.Time // 创建时间
	UpdatedAt   *gtime.Time // 更新时间
	Version     any         // 版本
}
