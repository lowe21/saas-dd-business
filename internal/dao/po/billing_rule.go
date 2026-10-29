// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package po

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// BillingRule is the golang structure for table billing_rule.
type BillingRule struct {
	Id          uint64      `json:"id"           orm:"id"           ` // 自增编号
	BillingId   string      `json:"billing_id"   orm:"billing_id"   ` // 计费编号
	RegionId    string      `json:"region_id"    orm:"region_id"    ` // 地区编号
	BillingRule string      `json:"billing_rule" orm:"billing_rule" ` // 计费规则
	Status      int         `json:"status"       orm:"status"       ` // 状态；0=禁用，1=启用
	CreatedAt   *gtime.Time `json:"created_at"   orm:"created_at"   ` // 创建时间
	UpdatedAt   *gtime.Time `json:"updated_at"   orm:"updated_at"   ` // 更新时间
	Version     int         `json:"version"      orm:"version"      ` // 乐观锁版本号
}
