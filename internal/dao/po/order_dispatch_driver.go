// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package po

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderDispatchDriver is the golang structure for table order_dispatch_driver.
type OrderDispatchDriver struct {
	Id          uint64      `json:"id"           orm:"id"           ` // 自增编号
	OrderId     string      `json:"order_id"     orm:"order_id"     ` // 订单编号
	DriverId    string      `json:"driver_id"    orm:"driver_id"    ` // 司机编号
	NoticeCount int         `json:"notice_count" orm:"notice_count" ` // 通知次数
	Status      string      `json:"status"       orm:"status"       ` // 状态；NOTIFIED=已通知，EXPIRED=已过期
	ExpiredAt   *gtime.Time `json:"expired_at"   orm:"expired_at"   ` // 过期时间
	CreatedAt   *gtime.Time `json:"created_at"   orm:"created_at"   ` // 创建时间
	UpdatedAt   *gtime.Time `json:"updated_at"   orm:"updated_at"   ` // 更新时间
	Version     int         `json:"version"      orm:"version"      ` // 版本
}
