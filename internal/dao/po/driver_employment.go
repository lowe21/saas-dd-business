// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package po

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// DriverEmployment is the golang structure for table driver_employment.
type DriverEmployment struct {
	Id              uint64      `json:"id"               orm:"id"               ` // 自增编号
	EmploymentId    string      `json:"employment_id"    orm:"employment_id"    ` // 用工编号
	RegionId        string      `json:"region_id"        orm:"region_id"        ` // 区域编号
	EmploymentType  string      `json:"employment_type"  orm:"employment_type"  ` // 用工类型；FULL_TIME=全职，PART_TIME=兼职
	MonthlyFee      float64     `json:"monthly_fee"      orm:"monthly_fee"      ` // 包月费用；单位：元/月
	CommissionRatio float64     `json:"commission_ratio" orm:"commission_ratio" ` // 抽成比例；单位：百分比/单
	CommissionFee   float64     `json:"commission_fee"   orm:"commission_fee"   ` // 抽成费用；单位：元/单
	Status          int         `json:"status"           orm:"status"           ` // 状态；0=禁用，1=启用
	CreatedAt       *gtime.Time `json:"created_at"       orm:"created_at"       ` // 创建时间
	UpdatedAt       *gtime.Time `json:"updated_at"       orm:"updated_at"       ` // 更新时间
	Version         int         `json:"version"          orm:"version"          ` // 版本
}
