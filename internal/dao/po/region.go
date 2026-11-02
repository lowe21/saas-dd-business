// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package po

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Region is the golang structure for table region.
type Region struct {
	Id            uint64      `json:"id"              orm:"id"              ` // 自增编号
	RegionId      string      `json:"region_id"       orm:"region_id"       ` // 区域编号
	RegionCode    string      `json:"region_code"     orm:"region_code"     ` // 区域编码
	RegionName    string      `json:"region_name"     orm:"region_name"     ` // 区域名称
	RegionFence   string      `json:"region_fence"    orm:"region_fence"    ` // 区域围栏
	BillingRuleId string      `json:"billing_rule_id" orm:"billing_rule_id" ` // 计费规则编号
	Status        int         `json:"status"          orm:"status"          ` // 状态；0=禁用，1=启用
	Sort          int         `json:"sort"            orm:"sort"            ` // 排序
	CreatedAt     *gtime.Time `json:"created_at"      orm:"created_at"      ` // 创建时间
	UpdatedAt     *gtime.Time `json:"updated_at"      orm:"updated_at"      ` // 更新时间
	Version       int         `json:"version"         orm:"version"         ` // 乐观锁版本号
}
