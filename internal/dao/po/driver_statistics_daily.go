// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package po

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// DriverStatisticsDaily is the golang structure for table driver_statistics_daily.
type DriverStatisticsDaily struct {
	Id             int64       `json:"id"              orm:"id"              ` // 自增编号
	DriverId       string      `json:"driver_id"       orm:"driver_id"       ` // 司机编号
	Date           *gtime.Time `json:"date"            orm:"date"            ` // 日期
	OrderCount     int         `json:"order_count"     orm:"order_count"     ` // 订单数
	IncomeAmount   float64     `json:"income_amount"   orm:"income_amount"   ` // 收入金额；单位：元
	OnlineDuration int         `json:"online_duration" orm:"online_duration" ` // 在线时长；单位：秒
	CreatedAt      *gtime.Time `json:"created_at"      orm:"created_at"      ` // 创建时间
	UpdatedAt      *gtime.Time `json:"updated_at"      orm:"updated_at"      ` // 更新时间
	Version        int         `json:"version"         orm:"version"         ` // 乐观锁版本号
}
