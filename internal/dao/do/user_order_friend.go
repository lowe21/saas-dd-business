// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// UserOrderFriend is the golang structure of table dd_user_order_friend for DAO operations like Where/Data.
type UserOrderFriend struct {
	g.Meta     `orm:"table:dd_user_order_friend, do:true"`
	Id         any         // 自增编号
	UserId     any         // 用户编号
	Date       *gtime.Time // 日期
	OrderCount any         // 下单次数
	CreatedAt  *gtime.Time // 创建时间
	UpdatedAt  *gtime.Time // 更新时间
	Version    any         // 乐观锁版本号
}
