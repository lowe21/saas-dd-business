package sms

import (
	"context"

	"saas-dd-business/internal/sdk/sms"
	"saas-dd-business/internal/service/dto"
)

// Send 发送短信
//
// 参数:
//   - ctx: 上下文
//   - in.PhoneNumber: 手机号码
//   - in.TemplateID: 模板编号
//   - in.TemplateContent: 模板内容
//
// 返回:
//   - out.MessageID: 消息编号
//   - err: 错误
func (s *SMS) Send(ctx context.Context, in *dto.SMSSendIn) (out *dto.SMSSendOut, err error) {
	instance, err := sms.Instance()
	if err != nil {
		return
	}

	sendResult, err := instance.Send(ctx, &sms.SendParam{
		PhoneNumber:     in.PhoneNumber,
		TemplateID:      in.TemplateID,
		TemplateContent: in.TemplateContent,
	})
	if err != nil {
		return
	}

	return &dto.SMSSendOut{
		MessageID: sendResult.MessageID,
	}, nil
}
