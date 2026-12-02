// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderTrack is the golang structure of table dd_order_track for DAO operations like Where/Data.
type OrderTrack struct {
	g.Meta    `orm:"table:dd_order_track, do:true"`
	Id        any         // 自增编号
	OrderId   any         // 订单编号
	Longitude any         // 经度
	Latitude  any         // 纬度
	Distance  any         // 距离；单位：米
	Timestamp any         // 时间戳；单位：毫秒
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
	Version   any         // 乐观锁版本号
}
