// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package po

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// MqDlx is the golang structure for table mq_dlx.
type MqDlx struct {
	Id               uint64      `json:"id"                orm:"id"                ` // 自增编号
	ExchangeName     string      `json:"exchange_name"     orm:"exchange_name"     ` // 交换机
	RoutingKey       string      `json:"routing_key"       orm:"routing_key"       ` // 路由
	MessageId        string      `json:"message_id"        orm:"message_id"        ` // 消息编号
	MessageBody      string      `json:"message_body"      orm:"message_body"      ` // 消息主体
	MessageTimestamp int64       `json:"message_timestamp" orm:"message_timestamp" ` // 消息时间戳；单位：毫秒
	CreatedAt        *gtime.Time `json:"created_at"        orm:"created_at"        ` // 创建消息
	UpdatedAt        *gtime.Time `json:"updated_at"        orm:"updated_at"        ` // 更新时间
	Version          int         `json:"version"           orm:"version"           ` // 版本
}
