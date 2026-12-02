// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package po

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderDispatchSchedule is the golang structure for table order_dispatch_schedule.
type OrderDispatchSchedule struct {
	Id             uint64      `json:"id"              orm:"id"              ` // 自增编号
	OrderId        string      `json:"order_id"        orm:"order_id"        ` // 订单编号
	DispatchPolicy string      `json:"dispatch_policy" orm:"dispatch_policy" ` // 派单策略；SYSTEM=系统派单，MIXED=混合派单，GRAB=抢单
	Round          int         `json:"round"           orm:"round"           ` // 轮次
	NextAt         *gtime.Time `json:"next_at"         orm:"next_at"         ` // 下次时间
	DeadlineAt     *gtime.Time `json:"deadline_at"     orm:"deadline_at"     ` // 截止时间
	CreatedAt      *gtime.Time `json:"created_at"      orm:"created_at"      ` // 创建时间
	UpdatedAt      *gtime.Time `json:"updated_at"      orm:"updated_at"      ` // 更新时间
	Version        int         `json:"version"         orm:"version"         ` // 乐观锁版本号
}
