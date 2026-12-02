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

	_, err = service.Order().BillingTick(ctx, &dto.OrderBillingTickIn{
		OrderID: in.OrderID,
	})

	return
}

func (o *OrderBilling) ConsumeDLX(context.Context, *rabbitmq.Message) error {
	// TODO 记录死信
	return nil
}
