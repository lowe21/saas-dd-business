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

func (o *OrderCancel) ExchangeName() string {
	return "order"
}

func (o *OrderCancel) RoutingKey() string {
	return "cancel"
}

func (o *OrderCancel) Consume(ctx context.Context, message *rabbitmq.Message) (err error) {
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

func (o *OrderCancel) ConsumeDLX(ctx context.Context, message *rabbitmq.Message) (err error) {
	_, err = service.MQ().DLX(ctx, &dto.MqDLXIn{
		ExchangeName: o.ExchangeName(),
		RoutingKey:   o.RoutingKey(),
		Message:      message,
	})

	return
}
