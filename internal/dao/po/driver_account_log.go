// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package po

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// DriverAccountLog is the golang structure for table driver_account_log.
type DriverAccountLog struct {
	Id           uint64      `json:"id"            orm:"id"            ` // 自增编号
	DriverId     string      `json:"driver_id"     orm:"driver_id"     ` // 司机编号
	OperatorId   string      `json:"operator_id"   orm:"operator_id"   ` // 操作人编号
	OperatorType string      `json:"operator_type" orm:"operator_type" ` // 操作人类型；DRIVER=司机，ADMIN=管理员，SYSTEM=系统
	OperatorName string      `json:"operator_name" orm:"operator_name" ` // 操作人名称
	Type         string      `json:"type"          orm:"type"          ` // 类型；BALANCE_RECHARGE=余额充值，ORDER_COMMISSION=订单抽成
	Amount       float64     `json:"amount"        orm:"amount"        ` // 金额；单位：元
	Describe     string      `json:"describe"      orm:"describe"      ` // 描述
	RelatedId    string      `json:"related_id"    orm:"related_id"    ` // 关联编号
	CreatedAt    *gtime.Time `json:"created_at"    orm:"created_at"    ` // 创建时间
	UpdatedAt    *gtime.Time `json:"updated_at"    orm:"updated_at"    ` // 更新时间
	Version      int         `json:"version"       orm:"version"       ` // 版本
}
