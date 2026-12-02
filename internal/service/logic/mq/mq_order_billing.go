package mq

import (
	"context"
	"uuid"

	"github.com/gogf/gf/v2/os/gtime"

	"github.com/lowe21/lxv/pkg/rabbitmq"

	"saas-dd-business/internal/service/dto"
)

// OrderBilling 订单计费消息
//
// 参数:
//   - ctx: 上下文
//   - in.OrderID: 订单编号
//   - in.Delay: 延迟；单位：毫秒
//
// 返回:
//   - out: 无
//   - err: 错误
func (m *MQ) OrderBilling(ctx context.Context, in *dto.MQOrderBillingIn) (out *dto.MQOrderBillingOut, err error) {
	if err = rabbitmq.Publish(ctx, "order", "billing", &rabbitmq.Message{
		ID:        uuid.NewV7().String(),
		Body:      in,
		Timestamp: gtime.TimestampMilli(),
	}, rabbitmq.WithDelay(in.Delay)); err != nil {
		return
	}

	return &dto.MQOrderBillingOut{}, nil
}
