// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// DriverEmploymentSignupLog is the golang structure of table dd_driver_employment_signup_log for DAO operations like Where/Data.
type DriverEmploymentSignupLog struct {
	g.Meta       `orm:"table:dd_driver_employment_signup_log, do:true"`
	Id           any         // 自增编号
	DriverId     any         // 司机编号
	RegionId     any         // 区域编号
	OperatorId   any         // 操作人编号
	OperatorType any         // 操作人类型；DRIVER=司机，ADMIN=管理员
	Content      any         // 内容
	CreatedAt    *gtime.Time // 创建时间
	UpdatedAt    *gtime.Time // 更新时间
	Version      any         // 版本
}
