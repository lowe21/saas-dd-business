// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package po

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderBilling is the golang structure for table order_billing.
type OrderBilling struct {
	Id              uint64      `json:"id"               orm:"id"               ` // 自增编号
	OrderId         string      `json:"order_id"         orm:"order_id"         ` // 订单编号
	ModeId          string      `json:"mode_id"          orm:"mode_id"          ` // 模式编号
	RuleDetails     string      `json:"rule_details"     orm:"rule_details"     ` // 规则明细
	DirectionPolicy string      `json:"direction_policy" orm:"direction_policy" ` // 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
	DrivingMileage  int         `json:"driving_mileage"  orm:"driving_mileage"  ` // 行驶里程；单位：米
	DrivingDuration int         `json:"driving_duration" orm:"driving_duration" ` // 行驶时长；单位：秒
	WaitingDuration int         `json:"waiting_duration" orm:"waiting_duration" ` // 等候时长；单位：秒
	FeeDetails      string      `json:"fee_details"      orm:"fee_details"      ` // 费用明细
	TotalAmount     float64     `json:"total_amount"     orm:"total_amount"     ` // 总金额；单位：元
	CreatedAt       *gtime.Time `json:"created_at"       orm:"created_at"       ` // 创建时间
	UpdatedAt       *gtime.Time `json:"updated_at"       orm:"updated_at"       ` // 更新时间
	Version         int         `json:"version"          orm:"version"          ` // 乐观锁版本号
}
