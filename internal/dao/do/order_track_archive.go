// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderTrackArchive is the golang structure of table dd_order_track_archive for DAO operations like Where/Data.
type OrderTrackArchive struct {
	g.Meta    `orm:"table:dd_order_track_archive, do:true"`
	Id        any         // 自增编号
	OrderId   any         // 订单编号
	NextAt    *gtime.Time // 下次时间
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
	Version   any         // 版本
}
