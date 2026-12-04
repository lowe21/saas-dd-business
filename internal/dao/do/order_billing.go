// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderBilling is the golang structure of table dd_order_billing for DAO operations like Where/Data.
type OrderBilling struct {
	g.Meta          `orm:"table:dd_order_billing, do:true"`
	Id              any         // 自增编号
	OrderId         any         // 订单编号
	RuleDetails     any         // 规则明细
	DirectionPolicy any         // 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
	DrivingMileage  any         // 行驶里程；单位：米
	DrivingDuration any         // 行驶时长；单位：秒
	WaitingDuration any         // 等候时长；单位：秒
	FeeDetails      any         // 费用明细
	TotalAmount     any         // 总金额；单位：元
	Status          any         // 状态；NOT_STARTED=未计费，IN_PROGRESS=计费中，FINISHED=计费结束
	CreatedAt       *gtime.Time // 创建时间
	UpdatedAt       *gtime.Time // 更新时间
	Version         any         // 版本
}
