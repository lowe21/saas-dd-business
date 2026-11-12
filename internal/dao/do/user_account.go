// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// UserAccount is the golang structure of table dd_user_account for DAO operations like Where/Data.
type UserAccount struct {
	g.Meta             `orm:"table:dd_user_account, do:true"`
	Id                 any         // 自增编号
	UserId             any         // 用户编号
	Balance            any         // 余额；单位：元
	TotalOrderCount    any         // 总订单数
	TotalPaymentAmount any         // 总支付金额；单位：元
	CreatedAt          *gtime.Time // 创建时间
	UpdatedAt          *gtime.Time // 更新时间
	Version            any         // 乐观锁版本号
}
