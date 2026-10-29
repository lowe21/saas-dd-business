// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package po

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderEvaluate is the golang structure for table order_evaluate.
type OrderEvaluate struct {
	Id        uint64      `json:"id"         orm:"id"         ` // 自增编号
	OrderId   string      `json:"order_id"   orm:"order_id"   ` // 订单编号
	UserId    string      `json:"user_id"    orm:"user_id"    ` // 用户编号
	DriverId  string      `json:"driver_id"  orm:"driver_id"  ` // 司机编号
	Rate      float64     `json:"rate"       orm:"rate"       ` // 评分
	Labels    string      `json:"labels"     orm:"labels"     ` // 标签，多个标签用空格分隔
	Comment   string      `json:"comment"    orm:"comment"    ` // 评论
	TipAmount float64     `json:"tip_amount" orm:"tip_amount" ` // 打赏金额；单位：元
	CreatedAt *gtime.Time `json:"created_at" orm:"created_at" ` // 创建时间
	UpdatedAt *gtime.Time `json:"updated_at" orm:"updated_at" ` // 更新时间
	Version   int         `json:"version"    orm:"version"    ` // 乐观锁版本号
}
