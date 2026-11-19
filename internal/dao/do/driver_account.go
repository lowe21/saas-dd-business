// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// DriverAccount is the golang structure of table dd_driver_account for DAO operations like Where/Data.
type DriverAccount struct {
	g.Meta            `orm:"table:dd_driver_account, do:true"`
	Id                any         // 自增编号
	DriverId          any         // 司机编号
	Balance           any         // 余额；单位：元
	WithdrawingAmount any         // 提现中金额；单位：元
	WithdrawnAmount   any         // 已提现金额；单位：元
	TotalOrderCount   any         // 总订单数
	TotalIncomeAmount any         // 总收入金额；单位：元
	CreatedAt         *gtime.Time // 创建时间
	UpdatedAt         *gtime.Time // 更新时间
	Version           any         // 乐观锁版本号
}
