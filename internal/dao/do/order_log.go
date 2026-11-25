// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderLog is the golang structure of table dd_order_log for DAO operations like Where/Data.
type OrderLog struct {
	g.Meta       `orm:"table:dd_order_log, do:true"`
	Id           any         // 自增编号
	OrderId      any         // 订单编号
	OperatorId   any         // 操作人编号
	OperatorType any         // 操作人类型；USER=用户，DRIVER=司机，ADMIN=管理员，SYSTEM=系统
	OperatorName any         // 操作人名称
	Content      any         // 内容
	Longitude    any         // 经度
	Latitude     any         // 纬度
	CreatedAt    *gtime.Time // 创建时间
	UpdatedAt    *gtime.Time // 更新时间
	Version      any         // 乐观锁版本号
}
