// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// DriverEmployment is the golang structure of table dd_driver_employment for DAO operations like Where/Data.
type DriverEmployment struct {
	g.Meta          `orm:"table:dd_driver_employment, do:true"`
	Id              any         // 自增编号
	EmploymentId    any         // 用工编号
	RegionId        any         // 区域编号
	EmploymentType  any         // 用工类型；FULL_TIME=全职，PART_TIME=兼职
	MonthlyFee      any         // 包月费用；单位：元/月
	CommissionRatio any         // 抽成比例；单位：百分比/单
	CommissionFee   any         // 抽成费用；单位：元/单
	Status          any         // 状态；0=禁用，1=启用
	CreatedAt       *gtime.Time // 创建时间
	UpdatedAt       *gtime.Time // 更新时间
	Version         any         // 版本
}
