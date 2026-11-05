// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package po

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserOrderCancel is the golang structure for table user_order_cancel.
type UserOrderCancel struct {
	Id          uint64      `json:"id"           orm:"id"           ` // 自增编号
	UserId      string      `json:"user_id"      orm:"user_id"      ` // 用户编号
	Date        *gtime.Time `json:"date"         orm:"date"         ` // 日期
	CancelCount int         `json:"cancel_count" orm:"cancel_count" ` // 取消次数
	CreatedAt   *gtime.Time `json:"created_at"   orm:"created_at"   ` // 创建时间
	UpdatedAt   *gtime.Time `json:"updated_at"   orm:"updated_at"   ` // 更新时间
	Version     int         `json:"version"      orm:"version"      ` // 乐观锁版本号
}
