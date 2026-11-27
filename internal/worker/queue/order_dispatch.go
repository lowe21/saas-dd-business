package queue

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"

	"github.com/lowe21/lxv/pkg/errcode"
	"github.com/lowe21/lxv/pkg/rabbitmq"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func init() {
	rabbitmq.SetQueueListener(&OrderDispatch{})
}

type OrderDispatch struct{}

func (c *OrderDispatch) ExchangeName() string {
	return "order"
}

func (c *OrderDispatch) RoutingKey() string {
	return "dispatch"
}

func (c *OrderDispatch) Consume(ctx context.Context, message *rabbitmq.Message) (err error) {
	in := &dto.MQOrderDispatchIn{}
	if err = gconv.Scan(message.Body, in); err != nil {
		return
	}

	switch in.DispatchPolicy {
	case constant.OrderDispatchPolicySYSTEM:
		_, err = service.Order().DispatchBySystem(ctx, &dto.OrderDispatchBySystemIn{
			OrderID: in.OrderID,
			Version: in.Version,
		})
	case constant.OrderDispatchPolicyMIXED:
		_, err = service.Order().DispatchByMixed(ctx, &dto.OrderDispatchByMixedIn{
			OrderID: in.OrderID,
			Version: in.Version,
		})
	case constant.OrderDispatchPolicyGRAB:
		_, err = service.Order().DispatchByGrab(ctx, &dto.OrderDispatchByGrabIn{
			OrderID: in.OrderID,
			Version: in.Version,
		})
	default:
		err = errcode.New(errcode.ErrValidationFailed, "派单策略无效")
	}

	return
}

func (c *OrderDispatch) ConsumeDLX(context.Context, *rabbitmq.Message) error {
	// TODO 记录死信
	return nil
}
