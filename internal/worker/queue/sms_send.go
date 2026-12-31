package queue

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"

	"github.com/lowe21/lxv/pkg/rabbitmq"

	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func init() {
	rabbitmq.SetQueueListener(&SMSSend{})
}

type SMSSend struct{}

func (s *SMSSend) ExchangeName() string {
	return "sms"
}

func (s *SMSSend) RoutingKey() string {
	return "send"
}

func (s *SMSSend) Consume(ctx context.Context, message *rabbitmq.Message) (err error) {
	in := &dto.MQSMSSendIn{}
	if err = gconv.Scan(message.Body, in); err != nil {
		return
	}

	_, err = service.SMS().Send(ctx, &dto.SMSSendIn{
		PhoneNumber:     in.PhoneNumber,
		TemplateID:      in.TemplateID,
		TemplateContent: in.TemplateContent,
	})

	return
}

func (s *SMSSend) ConsumeDLX(ctx context.Context, message *rabbitmq.Message) (err error) {
	_, err = service.MQ().DLX(ctx, &dto.MqDLXIn{
		ExchangeName: s.ExchangeName(),
		RoutingKey:   s.RoutingKey(),
		Message:      message,
	})

	return
}
