package dto

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/rabbitmq"
)

type (
	MqDLXIn struct {
		ExchangeName string            // 交换机
		RoutingKey   string            // 路由
		Message      *rabbitmq.Message // 消息
	}
	MqDLXOut struct{}
)

type (
	MQOrderBillingIn struct {
		OrderID string `json:"orderID"` // 订单编号
		Delay   int64  `json:"delay"`   // 延迟；单位：毫秒
	}
	MQOrderBillingOut struct{}
)

type (
	MQOrderCancelIn struct {
		OrderID      string `json:"orderID"`      // 订单编号
		CancelReason string `json:"cancelReason"` // 取消原因
		Version      int    `json:"version"`      // 版本
		Delay        int64  `json:"delay"`        // 延迟；单位：毫秒
	}
	MQOrderCancelOut struct{}
)

type (
	MQOrderDispatchIn struct {
		OrderID        string `json:"orderID"`        // 订单编号
		DispatchPolicy string `json:"dispatchPolicy"` // 派单策略；SYSTEM=系统派单，MIXED=混合派单，GRAB=抢单
		Version        int    `json:"version"`        // 版本
		Delay          int64  `json:"delay"`          // 延迟；单位：毫秒
	}
	MQOrderDispatchOut struct{}
)

type (
	MQSMSSendIn struct {
		PhoneNumber     string `json:"phoneNumber"`     // 手机号码
		TemplateID      string `json:"templateID"`      // 模板编号
		TemplateContent g.Map  `json:"templateContent"` // 模板内容
		Delay           int64  `json:"delay"`           // 延迟；单位：毫秒
	}
	MQSMSSendOut struct{}
)
