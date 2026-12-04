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
	orderID := ""
	nextAt := gtime.Now()
	deadlineAt := nextAt.Add(-constant.OrderDispatchFallbackDelay)

	for {
		condition := gdb.Map{
			model.WhereLTE(dao.OrderDispatchSchedule.NextAt): deadlineAt,
		}
		conditionOr := gdb.Map{}
		if orderID != "" {
			condition[model.WhereGTE(dao.OrderDispatchSchedule.NextAt)] = nextAt
			conditionOr[model.WhereGT(dao.OrderDispatchSchedule.OrderId)] = orderID
			conditionOr[model.WhereGT(dao.OrderDispatchSchedule.NextAt)] = nextAt
		}

		entities, modErr := model.FindAll[po.OrderDispatchSchedule](ctx, dao.OrderDispatchSchedule, model.WithFields(
			dao.OrderDispatchSchedule.OrderId, dao.OrderDispatchSchedule.DispatchPolicy, dao.OrderDispatchSchedule.NextAt, dao.OrderDispatchSchedule.Version,
		), model.WithCondition(condition), model.WithConditionOr(conditionOr), model.WithOrder(
			dao.OrderDispatchSchedule.NextAt, model.Asc,
		), model.WithOrder(
			dao.OrderDispatchSchedule.OrderId, model.Asc,
		), model.WithLimit(constant.OrderDispatchLimit))
		if modErr != nil {
			err = modErr
			return
		}
		if len(entities) == 0 {
			break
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

		index := len(entities) - 1
		orderID = entities[index].OrderId
		nextAt = entities[index].NextAt
	}

	return &dto.OrderDispatchScheduleOut{}, nil
}
