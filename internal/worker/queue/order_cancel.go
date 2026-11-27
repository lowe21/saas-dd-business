package queue

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"

	"github.com/lowe21/lxv/pkg/rabbitmq"

	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func init() {
	rabbitmq.SetQueueListener(&OrderCancel{})
}

type OrderCancel struct{}

func (c *OrderCancel) ExchangeName() string {
	return "order"
}

func (c *OrderCancel) RoutingKey() string {
	return "cancel"
}

func (c *OrderCancel) Consume(ctx context.Context, message *rabbitmq.Message) (err error) {
	in := &dto.MQOrderCancelIn{}
	if err = gconv.Scan(message.Body, in); err != nil {
		return
	}

	_, err = service.Order().CancelBySystem(ctx, &dto.OrderCancelBySystemIn{
		OrderID:      in.OrderID,
		CancelReason: in.CancelReason,
		Version:      in.Version,
	})

	return
}

func (c *OrderCancel) ConsumeDLX(context.Context, *rabbitmq.Message) error {
	// TODO 记录死信
	return nil
}
