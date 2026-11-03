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
	g.Meta                      `orm:"table:dd_order_billing, do:true"`
	Id                          any         // 自增编号
	OrderId                     any         // 订单编号
	DrivingMileage              any         // 行驶里程；单位：公里
	DrivingMileageInsideRegion  any         // 区域内行驶里程；单位：公里
	DrivingMileageOutsideRegion any         // 区域外行驶里程；单位：公里
	DrivingDuration             any         // 行驶时长；单位：分钟
	WaitingDuration             any         // 等候时长；单位：分钟
	BillingRuleId               any         // 计费规则编号
	BillingRuleDetails          any         // 计费规则明细
	FeeDetails                  any         // 费用明细
	TotalAmount                 any         // 总金额；单位：元
	CreatedAt                   *gtime.Time // 创建时间
	UpdatedAt                   *gtime.Time // 更新时间
	Version                     any         // 乐观锁版本号
}
