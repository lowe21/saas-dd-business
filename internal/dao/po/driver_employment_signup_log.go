// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package po

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// DriverEmploymentSignupLog is the golang structure for table driver_employment_signup_log.
type DriverEmploymentSignupLog struct {
	Id           uint64      `json:"id"            orm:"id"            ` // 自增编号
	DriverId     string      `json:"driver_id"     orm:"driver_id"     ` // 司机编号
	RegionId     string      `json:"region_id"     orm:"region_id"     ` // 区域编号
	OperatorId   string      `json:"operator_id"   orm:"operator_id"   ` // 操作人编号
	OperatorType string      `json:"operator_type" orm:"operator_type" ` // 操作人类型；DRIVER=司机，ADMIN=管理员
	Content      string      `json:"content"       orm:"content"       ` // 内容
	CreatedAt    *gtime.Time `json:"created_at"    orm:"created_at"    ` // 创建时间
	UpdatedAt    *gtime.Time `json:"updated_at"    orm:"updated_at"    ` // 更新时间
	Version      int         `json:"version"       orm:"version"       ` // 版本
}
