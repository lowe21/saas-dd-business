// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package po

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// BillingRule is the golang structure for table billing_rule.
type BillingRule struct {
	Id              uint64      `json:"id"               orm:"id"               ` // 自增编号
	RuleId          string      `json:"rule_id"          orm:"rule_id"          ` // 规则编号
	RegionId        string      `json:"region_id"        orm:"region_id"        ` // 地区编号
	RuleName        string      `json:"rule_name"        orm:"rule_name"        ` // 规则名称
	RuleDetails     string      `json:"rule_details"     orm:"rule_details"     ` // 规则明细
	DirectionPolicy string      `json:"direction_policy" orm:"direction_policy" ` // 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
	IsDefault       int         `json:"is_default"       orm:"is_default"       ` // 是否默认；0=否，1=是
	Status          int         `json:"status"           orm:"status"           ` // 状态；0=禁用，1=启用
	CreatedAt       *gtime.Time `json:"created_at"       orm:"created_at"       ` // 创建时间
	UpdatedAt       *gtime.Time `json:"updated_at"       orm:"updated_at"       ` // 更新时间
	Version         int         `json:"version"          orm:"version"          ` // 乐观锁版本号
}
