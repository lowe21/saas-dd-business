package mq

import (
	"context"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/do"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service/dto"
)

// DLX 死信消息
//
// 参数:
//   - ctx: 上下文
//   - in.ExchangeName: 交换机
//   - in.RoutingKey: 路由
//   - in.Message: 消息
//
// 返回:
//   - out: 无
//   - err: 错误
func (m *MQ) DLX(ctx context.Context, in *dto.MqDLXIn) (out *dto.MqDLXOut, err error) {
	if _, err = model.Insert[po.MqDlx](ctx, dao.MqDlx, &do.MqDlx{
		ExchangeName:     in.ExchangeName,
		RoutingKey:       in.RoutingKey,
		MessageId:        in.Message.ID,
		MessageBody:      in.Message.Body,
		MessageTimestamp: in.Message.Timestamp,
	}); err != nil {
		return
	}

	return &dto.MqDLXOut{}, nil
}
