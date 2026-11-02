// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Region is the golang structure of table dd_region for DAO operations like Where/Data.
type Region struct {
	g.Meta        `orm:"table:dd_region, do:true"`
	Id            any         // 自增编号
	RegionId      any         // 区域编号
	RegionCode    any         // 区域编码
	RegionName    any         // 区域名称
	RegionFence   any         // 区域围栏
	BillingRuleId any         // 计费规则编号
	Status        any         // 状态；0=禁用，1=启用
	Sort          any         // 排序
	CreatedAt     *gtime.Time // 创建时间
	UpdatedAt     *gtime.Time // 更新时间
	Version       any         // 乐观锁版本号
}
