// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// MqDlx is the golang structure of table dd_mq_dlx for DAO operations like Where/Data.
type MqDlx struct {
	g.Meta           `orm:"table:dd_mq_dlx, do:true"`
	Id               any         // 自增编号
	ExchangeName     any         // 交换机
	RoutingKey       any         // 路由
	MessageId        any         // 消息编号
	MessageBody      any         // 消息主体
	MessageTimestamp any         // 消息时间戳；单位：毫秒
	CreatedAt        *gtime.Time // 创建消息
	UpdatedAt        *gtime.Time // 更新时间
	Version          any         // 版本
}
