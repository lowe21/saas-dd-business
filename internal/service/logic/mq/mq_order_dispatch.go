package mq

import (
	"context"
	"uuid"

	"github.com/gogf/gf/v2/os/gtime"

	"github.com/lowe21/lxv/pkg/rabbitmq"

	"saas-dd-business/internal/service/dto"
)

// OrderDispatch 派单消息
//
// 参数:
//   - ctx: 上下文
//   - in.OrderID: 订单编号
//   - in.DispatchPolicy: 派单策略；SYSTEM=系统派单，MIXED=混合派单，GRAB=抢单
//   - in.Version: 乐观锁版本号
//   - in.Delay: 延迟；单位：毫秒
//
// 返回:
//   - out: 无
//   - err: 错误
func (m *MQ) OrderDispatch(ctx context.Context, in *dto.MQOrderDispatchIn) (out *dto.MQOrderDispatchOut, err error) {
	if err = rabbitmq.Publish(ctx, "order", "dispatch", &rabbitmq.Message{
		ID:        uuid.NewV7().String(),
		Body:      in,
		Timestamp: gtime.TimestampMilli(),
	}, rabbitmq.WithDelay(in.Delay)); err != nil {
		return
	}

	return &dto.MQOrderDispatchOut{}, nil
}
