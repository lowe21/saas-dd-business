// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package po

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// DriverOnlineDuration is the golang structure for table driver_online_duration.
type DriverOnlineDuration struct {
	Id             uint64      `json:"id"              orm:"id"              ` // 自增编号
	DriverId       string      `json:"driver_id"       orm:"driver_id"       ` // 司机编号
	Date           *gtime.Time `json:"date"            orm:"date"            ` // 日期
	Hour           int         `json:"hour"            orm:"hour"            ` // 小时
	OnlineDuration int         `json:"online_duration" orm:"online_duration" ` // 在线时长；单位：秒
	CreatedAt      *gtime.Time `json:"created_at"      orm:"created_at"      ` // 创建时间
	UpdatedAt      *gtime.Time `json:"updated_at"      orm:"updated_at"      ` // 更新时间
	Version        int         `json:"version"         orm:"version"         ` // 版本
}
