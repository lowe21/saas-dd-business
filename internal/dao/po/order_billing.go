// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package po

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderBilling is the golang structure for table order_billing.
type OrderBilling struct {
	Id                        uint64      `json:"id"                           orm:"id"                           ` // 自增编号
	OrderId                   string      `json:"order_id"                     orm:"order_id"                     ` // 订单编号
	DriveMileage              float64     `json:"drive_mileage"                orm:"drive_mileage"                ` // 行驶里程；单位：公里
	DriveMileageWithinRegion  float64     `json:"drive_mileage_within_region"  orm:"drive_mileage_within_region"  ` // 区域内行驶里程；单位：公里
	DriveMileageWithoutRegion float64     `json:"drive_mileage_without_region" orm:"drive_mileage_without_region" ` // 区域外行驶里程；单位：公里
	DriveDuration             int         `json:"drive_duration"               orm:"drive_duration"               ` // 行驶时长；单位：分钟
	WaitDuration              int         `json:"wait_duration"                orm:"wait_duration"                ` // 等待时长；单位：分钟
	BillingId                 string      `json:"billing_id"                   orm:"billing_id"                   ` // 计费编号
	BillingRule               string      `json:"billing_rule"                 orm:"billing_rule"                 ` // 计费规则
	BillingDetail             string      `json:"billing_detail"               orm:"billing_detail"               ` // 计费明细
	TotalAmount               float64     `json:"total_amount"                 orm:"total_amount"                 ` // 总金额；单位：元
	CreatedAt                 *gtime.Time `json:"created_at"                   orm:"created_at"                   ` // 创建时间
	UpdatedAt                 *gtime.Time `json:"updated_at"                   orm:"updated_at"                   ` // 更新时间
	Version                   int         `json:"version"                      orm:"version"                      ` // 乐观锁版本号
}
