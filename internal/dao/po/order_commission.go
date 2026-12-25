// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package po

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderCommission is the golang structure for table order_commission.
type OrderCommission struct {
	Id                   uint64      `json:"id"                     orm:"id"                     ` // 自增编号
	OrderId              string      `json:"order_id"               orm:"order_id"               ` // 订单编号
	CommissionRatio      float64     `json:"commission_ratio"       orm:"commission_ratio"       ` // 抽成比例；单位：百分比/单
	CommissionFee        float64     `json:"commission_fee"         orm:"commission_fee"         ` // 抽成费用；单位：元/单
	ExtraCommissionRatio float64     `json:"extra_commission_ratio" orm:"extra_commission_ratio" ` // 额外抽成比例；单位：百分比/单
	ExtraCommissionFee   float64     `json:"extra_commission_fee"   orm:"extra_commission_fee"   ` // 额外抽成费用；单位：元/单
	CommissionAmount     float64     `json:"commission_amount"      orm:"commission_amount"      ` // 抽成金额；单位：元
	CreatedAt            *gtime.Time `json:"created_at"             orm:"created_at"             ` // 创建时间
	UpdatedAt            *gtime.Time `json:"updated_at"             orm:"updated_at"             ` // 更新时间
	Version              int         `json:"version"                orm:"version"                ` // 版本
}
