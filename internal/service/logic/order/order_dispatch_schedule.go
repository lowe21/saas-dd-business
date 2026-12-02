package order

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// DispatchSchedule 订单派单调度
//
// 参数:
//   - ctx: 上下文
//   - in: 无
//
// 返回:
//   - out: 无
//   - err: 错误
func (o *Order) DispatchSchedule(ctx context.Context, _ *dto.OrderDispatchScheduleIn) (out *dto.OrderDispatchScheduleOut, err error) {
	entities, err := model.FindAll[po.OrderDispatchSchedule](ctx, dao.OrderDispatchSchedule, model.WithFields(
		dao.OrderDispatchSchedule.OrderId, dao.OrderDispatchSchedule.DispatchPolicy, dao.OrderDispatchSchedule.Version,
	), model.WithCondition(gdb.Map{
		model.WhereLTE(dao.OrderDispatchSchedule.NextAt): gtime.Now().Add(-constant.OrderDispatchFallbackDelay),
	}), model.WithOrder(
		dao.OrderDispatchSchedule.NextAt, model.Asc,
	), model.WithLimit(constant.OrderDispatchLimit))
	if err != nil {
		return
	}

	for _, entity := range entities {
		if _, svcErr := service.MQ().OrderDispatch(ctx, &dto.MQOrderDispatchIn{
			OrderID:        entity.OrderId,
			DispatchPolicy: entity.DispatchPolicy,
			Version:        entity.Version,
		}); svcErr != nil {
			g.Log().Error(ctx, svcErr)
		}
	}

	return &dto.OrderDispatchScheduleOut{}, nil
}
