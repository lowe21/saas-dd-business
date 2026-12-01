// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package po

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderWaiting is the golang structure for table order_waiting.
type OrderWaiting struct {
	Id        uint64      `json:"id"         orm:"id"         ` // 自增编号
	OrderId   string      `json:"order_id"   orm:"order_id"   ` // 订单编号
	Type      string      `json:"type"       orm:"type"       ` // 类型；STARTED=开始等候，ENDED=结束等候
	Status    string      `json:"status"     orm:"status"     ` // 状态；WAITING=等候中，WAITING_MIDWAY=中途等候
	CreatedAt *gtime.Time `json:"created_at" orm:"created_at" ` // 创建时间
	UpdatedAt *gtime.Time `json:"updated_at" orm:"updated_at" ` // 更新时间
}
