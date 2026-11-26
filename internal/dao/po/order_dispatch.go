// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package po

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderDispatch is the golang structure for table order_dispatch.
type OrderDispatch struct {
	Id         uint64      `json:"id"          orm:"id"          ` // 自增编号
	OrderId    string      `json:"order_id"    orm:"order_id"    ` // 订单编号
	DriverIds  string      `json:"driver_ids"  orm:"driver_ids"  ` // 司机编号
	Round      int         `json:"round"       orm:"round"       ` // 轮次
	NextAt     *gtime.Time `json:"next_at"     orm:"next_at"     ` // 下次执行时间
	DeadlineAt *gtime.Time `json:"deadline_at" orm:"deadline_at" ` // 派单截止时间
	CreatedAt  *gtime.Time `json:"created_at"  orm:"created_at"  ` // 创建时间
	UpdatedAt  *gtime.Time `json:"updated_at"  orm:"updated_at"  ` // 更新时间
	Version    int         `json:"version"     orm:"version"     ` // 乐观锁版本号
}
