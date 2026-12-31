// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// UserAccountLog is the golang structure of table dd_user_account_log for DAO operations like Where/Data.
type UserAccountLog struct {
	g.Meta       `orm:"table:dd_user_account_log, do:true"`
	Id           any         // 自增编号
	UserId       any         // 用户编号
	OperatorId   any         // 操作人编号
	OperatorType any         // 操作人类型；USER=用户，ADMIN=管理员，SYSTEM=系统
	OperatorName any         // 操作人名称
	Type         any         // 类型；BALANCE_RECHARGE=余额充值，ORDER_PAYMENT=订单支付
	Amount       any         // 金额；单位：元
	Describe     any         // 描述
	RelatedId    any         // 关联编号
	CreatedAt    *gtime.Time // 创建时间
	UpdatedAt    *gtime.Time // 更新时间
	Version      any         // 版本
}
