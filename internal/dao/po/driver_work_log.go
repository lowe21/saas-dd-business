// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package po

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// DriverWorkLog is the golang structure for table driver_work_log.
type DriverWorkLog struct {
	Id        uint        `json:"id"         orm:"id"         ` // 自增编号
	DriverId  string      `json:"driver_id"  orm:"driver_id"  ` // 司机编号
	Longitude float64     `json:"longitude"  orm:"longitude"  ` // 经度
	Latitude  float64     `json:"latitude"   orm:"latitude"   ` // 纬度
	Status    int         `json:"status"     orm:"status"     ` // 状态；0=关闭，1=开启
	CreatedAt *gtime.Time `json:"created_at" orm:"created_at" ` // 创建时间
	UpdatedAt *gtime.Time `json:"updated_at" orm:"updated_at" ` // 更新时间
	Version   int         `json:"version"    orm:"version"    ` // 版本
}
