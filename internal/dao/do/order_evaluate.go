// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderEvaluate is the golang structure of table dd_order_evaluate for DAO operations like Where/Data.
type OrderEvaluate struct {
	g.Meta    `orm:"table:dd_order_evaluate, do:true"`
	Id        any         // 自增编号
	OrderId   any         // 订单编号
	UserId    any         // 用户编号
	DriverId  any         // 司机编号
	Rate      any         // 评分
	Labels    any         // 标签，多个标签用空格分隔
	Comment   any         // 评论
	TipAmount any         // 打赏金额；单位：元
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
	Version   any         // 乐观锁版本号
}
