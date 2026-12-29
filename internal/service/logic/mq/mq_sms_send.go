package mq

import (
	"context"
	"uuid"

	"github.com/gogf/gf/v2/os/gtime"

	"github.com/lowe21/lxv/pkg/rabbitmq"

	"saas-dd-business/internal/service/dto"
)

// SMSSend 发送短信消息
//
// 参数:
//   - ctx: 上下文
//   - in.PhoneNumber: 手机号码
//   - in.TemplateID: 模板编号
//   - in.TemplateContent: 模板内容
//   - in.Delay: 延迟；单位：毫秒
//
// 返回:
//   - out: 无
//   - err: 错误
func (m *MQ) SMSSend(ctx context.Context, in *dto.MQSMSSendIn) (out *dto.MQSMSSendOut, err error) {
	if err = rabbitmq.Publish(ctx, "sms", "send", &rabbitmq.Message{
		ID:        uuid.NewV7().String(),
		Body:      in,
		Timestamp: gtime.TimestampMilli(),
	}, rabbitmq.WithDelay(in.Delay)); err != nil {
		return
	}

	return &dto.MQSMSSendOut{}, nil
}
