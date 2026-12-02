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

// DispatchScheduleInfo 派单调度信息
//
// 参数:
//   - ctx: 上下文
//   - in.OrderID: 订单编号
//
// 返回:
//   - out.DispatchPolicy: 派单策略；SYSTEM=系统派单，MIXED=混合派单，GRAB=抢单
//   - out.Round: 轮次
//   - out.NextAt: 下次时间
//   - out.DeadlineAt: 截止时间
//   - out.Version: 乐观锁版本号
//   - err: 错误
func (o *Order) DispatchScheduleInfo(ctx context.Context, in *dto.OrderDispatchScheduleInfoIn) (out *dto.OrderDispatchScheduleInfoOut, err error) {
	out, err = service.Order().DispatchScheduleInfoOrNil(ctx, in)
	if err != nil {
		return
	}
	if out == nil {
		err = errcode.New(errcode.ErrValidationFailed, "派单不存在")
	}

	return
}

// DispatchScheduleInfoOrNil 派单调度信息，不存在则返回nil
//
// 参数:
//   - ctx: 上下文
//   - in.OrderID: 订单编号
//
// 返回:
//   - out.DispatchPolicy: 派单策略；SYSTEM=系统派单，MIXED=混合派单，GRAB=抢单
//   - out.Round: 轮次
//   - out.NextAt: 下次时间
//   - out.DeadlineAt: 截止时间
//   - out.Version: 乐观锁版本号
//   - err: 错误
func (o *Order) DispatchScheduleInfoOrNil(ctx context.Context, in *dto.OrderDispatchScheduleInfoIn) (out *dto.OrderDispatchScheduleInfoOut, err error) {
	entity, err := model.FindOne[po.OrderDispatchSchedule](ctx, dao.OrderDispatchSchedule, model.WithUK(gdb.Map{
		dao.OrderDispatchSchedule.OrderId: in.OrderID,
	}))
	if err != nil || entity == nil {
		return
	}

	return &dto.OrderDispatchScheduleInfoOut{
		DispatchPolicy: entity.DispatchPolicy,
		Round:          entity.Round,
		NextAt:         entity.NextAt,
		DeadlineAt:     entity.DeadlineAt,
		Version:        entity.Version,
	}, nil
}
