// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package po

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserAccount is the golang structure for table user_account.
type UserAccount struct {
	Id                 uint64      `json:"id"                   orm:"id"                   ` // 自增编号
	UserId             string      `json:"user_id"              orm:"user_id"              ` // 用户编号
	Balance            float64     `json:"balance"              orm:"balance"              ` // 余额；单位：元
	TotalOrderCount    int         `json:"total_order_count"    orm:"total_order_count"    ` // 总订单数
	TotalPaymentAmount float64     `json:"total_payment_amount" orm:"total_payment_amount" ` // 总支付金额；单位：元
	CreatedAt          *gtime.Time `json:"created_at"           orm:"created_at"           ` // 创建时间
	UpdatedAt          *gtime.Time `json:"updated_at"           orm:"updated_at"           ` // 更新时间
	Version            int         `json:"version"              orm:"version"              ` // 乐观锁版本号
}
