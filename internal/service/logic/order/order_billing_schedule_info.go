package order

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"

	"github.com/lowe21/lxv/pkg/errcode"
	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// BillingScheduleInfo 订单计费调度信息
//
// 参数:
//   - ctx: 上下文
//   - in.OrderID: 订单编号
//
// 返回:
//   - out.NextAt: 下次时间
//   - out.Version: 版本
//   - err: 错误
func (o *Order) BillingScheduleInfo(ctx context.Context, in *dto.OrderBillingScheduleInfoIn) (out *dto.OrderBillingScheduleInfoOut, err error) {
	out, err = service.Order().BillingScheduleInfoOrNil(ctx, in)
	if err != nil {
		return
	}
	if out == nil {
		err = errcode.New(errcode.ErrValidationFailed, "订单计费调度不存在")
	}

	return
}

// BillingScheduleInfoOrNil 订单计费调度信息，不存在则返回nil
//
// 参数:
//   - ctx: 上下文
//   - in.OrderID: 订单编号
//
// 返回:
//   - out.NextAt: 下次时间
//   - out.Version: 版本
//   - err: 错误
func (o *Order) BillingScheduleInfoOrNil(ctx context.Context, in *dto.OrderBillingScheduleInfoIn) (out *dto.OrderBillingScheduleInfoOut, err error) {
	entity, err := model.FindOne[po.OrderBillingSchedule](ctx, dao.OrderBillingSchedule, model.WithUK(gdb.Map{
		dao.OrderBillingSchedule.OrderId: in.OrderID,
	}))
	if err != nil || entity == nil {
		return
	}

	return &dto.OrderBillingScheduleInfoOut{
		NextAt:  entity.NextAt,
		Version: entity.Version,
	}, nil
}
