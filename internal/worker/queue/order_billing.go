package queue

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"

	"github.com/lowe21/lxv/pkg/rabbitmq"

	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func init() {
	rabbitmq.SetQueueListener(&OrderBilling{})
}

type OrderBilling struct{}

func (o *OrderBilling) ExchangeName() string {
	return "order"
}

func (o *OrderBilling) RoutingKey() string {
	return "billing"
}

func (o *OrderBilling) Consume(ctx context.Context, message *rabbitmq.Message) (err error) {
	in := &dto.MQOrderBillingIn{}
	if err = gconv.Scan(message.Body, in); err != nil {
		return
	}

	_, err = service.Order().Billing(ctx, &dto.OrderBillingIn{
		OrderID: in.OrderID,
	})

	return
}

func (o *OrderBilling) ConsumeDLX(ctx context.Context, message *rabbitmq.Message) (err error) {
	_, err = service.MQ().DLX(ctx, &dto.MqDLXIn{
		ExchangeName: o.ExchangeName(),
		RoutingKey:   o.RoutingKey(),
		Message:      message,
	})

	return
}
