// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package po

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// DriverAccount is the golang structure for table driver_account.
type DriverAccount struct {
	Id                uint64      `json:"id"                  orm:"id"                  ` // 自增编号
	DriverId          string      `json:"driver_id"           orm:"driver_id"           ` // 司机编号
	Balance           float64     `json:"balance"             orm:"balance"             ` // 余额；单位：元
	WithdrawingAmount float64     `json:"withdrawing_amount"  orm:"withdrawing_amount"  ` // 提现中金额；单位：元
	WithdrawnAmount   float64     `json:"withdrawn_amount"    orm:"withdrawn_amount"    ` // 已提现金额；单位：元
	TotalOrderCount   int         `json:"total_order_count"   orm:"total_order_count"   ` // 总订单数
	TotalIncomeAmount float64     `json:"total_income_amount" orm:"total_income_amount" ` // 总收入金额；单位：元
	CreatedAt         *gtime.Time `json:"created_at"          orm:"created_at"          ` // 创建时间
	UpdatedAt         *gtime.Time `json:"updated_at"          orm:"updated_at"          ` // 更新时间
	Version           int         `json:"version"             orm:"version"             ` // 乐观锁版本号
}
