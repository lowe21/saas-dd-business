// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// BillingRule is the golang structure of table dd_billing_rule for DAO operations like Where/Data.
type BillingRule struct {
	g.Meta             `orm:"table:dd_billing_rule, do:true"`
	Id                 any         // 自增编号
	BillingRuleId      any         // 计费规则编号
	RegionId           any         // 地区编号
	BillingRuleName    any         // 计费规则名称
	BillingRuleDetails any         // 计费规则明细
	DirectionPolicy    any         // 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
	IsDefault          any         // 是否默认；0=否，1=是
	Status             any         // 状态；0=禁用，1=启用
	CreatedAt          *gtime.Time // 创建时间
	UpdatedAt          *gtime.Time // 更新时间
	Version            any         // 乐观锁版本号
}
