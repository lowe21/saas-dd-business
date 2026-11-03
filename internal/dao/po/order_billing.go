// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package po

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderBilling is the golang structure for table order_billing.
type OrderBilling struct {
	Id                          uint64      `json:"id"                             orm:"id"                             ` // 自增编号
	OrderId                     string      `json:"order_id"                       orm:"order_id"                       ` // 订单编号
	DrivingMileage              float64     `json:"driving_mileage"                orm:"driving_mileage"                ` // 行驶里程；单位：公里
	DrivingMileageInsideRegion  float64     `json:"driving_mileage_inside_region"  orm:"driving_mileage_inside_region"  ` // 区域内行驶里程；单位：公里
	DrivingMileageOutsideRegion float64     `json:"driving_mileage_outside_region" orm:"driving_mileage_outside_region" ` // 区域外行驶里程；单位：公里
	DrivingDuration             int         `json:"driving_duration"               orm:"driving_duration"               ` // 行驶时长；单位：分钟
	WaitingDuration             int         `json:"waiting_duration"               orm:"waiting_duration"               ` // 等候时长；单位：分钟
	BillingRuleId               string      `json:"billing_rule_id"                orm:"billing_rule_id"                ` // 计费规则编号
	BillingRuleDetails          string      `json:"billing_rule_details"           orm:"billing_rule_details"           ` // 计费规则明细
	FeeDetails                  string      `json:"fee_details"                    orm:"fee_details"                    ` // 费用明细
	TotalAmount                 float64     `json:"total_amount"                   orm:"total_amount"                   ` // 总金额；单位：元
	CreatedAt                   *gtime.Time `json:"created_at"                     orm:"created_at"                     ` // 创建时间
	UpdatedAt                   *gtime.Time `json:"updated_at"                     orm:"updated_at"                     ` // 更新时间
	Version                     int         `json:"version"                        orm:"version"                        ` // 乐观锁版本号
}
