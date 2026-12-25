// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderCommission is the golang structure of table dd_order_commission for DAO operations like Where/Data.
type OrderCommission struct {
	g.Meta               `orm:"table:dd_order_commission, do:true"`
	Id                   any         // 自增编号
	OrderId              any         // 订单编号
	CommissionRatio      any         // 抽成比例；单位：百分比/单
	CommissionFee        any         // 抽成费用；单位：元/单
	ExtraCommissionRatio any         // 额外抽成比例；单位：百分比/单
	ExtraCommissionFee   any         // 额外抽成费用；单位：元/单
	CommissionAmount     any         // 抽成金额；单位：元
	CreatedAt            *gtime.Time // 创建时间
	UpdatedAt            *gtime.Time // 更新时间
	Version              any         // 版本
}
