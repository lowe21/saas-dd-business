// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// UserOrderCurrent is the golang structure of table dd_user_order_current for DAO operations like Where/Data.
type UserOrderCurrent struct {
	g.Meta    `orm:"table:dd_user_order_current, do:true"`
	Id        any         // 自增编号
	UserId    any         // 用户编号
	OrderId   any         // 订单编号
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
	Version   any         // 乐观锁版本号
}
