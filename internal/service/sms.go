// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	"saas-dd-business/internal/service/dto"
)

type (
	ISMS interface {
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
		Send(ctx context.Context, in *dto.SMSSentIn) (out *dto.SMSSentOut, err error)
	}
)

var (
	localSMS ISMS
)

func SMS() ISMS {
	if localSMS == nil {
		panic("implement not found for interface ISMS, forgot register?")
	}
	return localSMS
}

func RegisterSMS(i ISMS) {
	localSMS = i
}
