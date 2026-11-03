// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package po

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderEstimate is the golang structure for table order_estimate.
type OrderEstimate struct {
	Id                           uint64      `json:"id"                              orm:"id"                              ` // 自增编号
	EstimateId                   string      `json:"estimate_id"                     orm:"estimate_id"                     ` // 预估编号
	RegionId                     string      `json:"region_id"                       orm:"region_id"                       ` // 区域编号
	UserId                       string      `json:"user_id"                         orm:"user_id"                         ` // 用户编号
	OriginAddress                string      `json:"origin_address"                  orm:"origin_address"                  ` // 出发地
	OriginLongitude              float64     `json:"origin_longitude"                orm:"origin_longitude"                ` // 出发地经度
	OriginLatitude               float64     `json:"origin_latitude"                 orm:"origin_latitude"                 ` // 出发地纬度
	DestinationAddress           string      `json:"destination_address"             orm:"destination_address"             ` // 目的地
	DestinationLongitude         float64     `json:"destination_longitude"           orm:"destination_longitude"           ` // 目的地经度
	DestinationLatitude          float64     `json:"destination_latitude"            orm:"destination_latitude"            ` // 目的地纬度
	BillingRuleId                string      `json:"billing_rule_id"                 orm:"billing_rule_id"                 ` // 计费规则编号
	BillingRuleDetails           string      `json:"billing_rule_details"            orm:"billing_rule_details"            ` // 计费规则明细
	EstimateMileage              float64     `json:"estimate_mileage"                orm:"estimate_mileage"                ` // 预估里程；单位：公里
	EstimateMileageInsideRegion  float64     `json:"estimate_mileage_inside_region"  orm:"estimate_mileage_inside_region"  ` // 预估区域内里程；单位：公里
	EstimateMileageOutsideRegion float64     `json:"estimate_mileage_outside_region" orm:"estimate_mileage_outside_region" ` // 预估区域外里程；单位：公里
	EstimateDuration             int         `json:"estimate_duration"               orm:"estimate_duration"               ` // 预估时长：单位：分钟
	EstimateDetails              string      `json:"estimate_details"                orm:"estimate_details"                ` // 预估明细
	EstimateAmount               float64     `json:"estimate_amount"                 orm:"estimate_amount"                 ` // 预估金额；单位：元
	CreatedAt                    *gtime.Time `json:"created_at"                      orm:"created_at"                      ` // 创建时间
	UpdatedAt                    *gtime.Time `json:"updated_at"                      orm:"updated_at"                      ` // 更新时间
	Version                      int         `json:"version"                         orm:"version"                         ` // 乐观锁版本号
}
