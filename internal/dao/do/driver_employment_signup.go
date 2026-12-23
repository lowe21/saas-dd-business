// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// DriverEmploymentSignup is the golang structure of table dd_driver_employment_signup for DAO operations like Where/Data.
type DriverEmploymentSignup struct {
	g.Meta          `orm:"table:dd_driver_employment_signup, do:true"`
	Id              any         // 自增编号
	DriverId        any         // 司机编号
	RegionId        any         // 区域编号
	EmploymentId    any         // 用工编号
	EmploymentType  any         // 用工类型；FULL_TIME=全职，PART_TIME=兼职
	MonthlyFee      any         // 包月费用；单位：元/月
	CommissionRatio any         // 抽成比例；单位：百分比/单
	CommissionFee   any         // 抽成费用；单位：元/单
	ExpiredAt       *gtime.Time // 到期时间
	CreatedAt       *gtime.Time // 创建时间
	UpdatedAt       *gtime.Time // 更新时间
	Version         any         // 版本
}
