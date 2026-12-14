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

// DispatchSchedule 派单调度
//
// 参数:
//   - ctx: 上下文
//   - in: 无
//
// 返回:
//   - out: 无
//   - err: 错误
func (o *Order) DispatchSchedule(ctx context.Context, _ *dto.OrderDispatchScheduleIn) (out *dto.OrderDispatchScheduleOut, err error) {
	id := uint64(0)
	nextAt := (*gtime.Time)(nil)
	deadlineAt := gtime.Now().Add(-constant.OrderDispatchFallbackDelay)

	for {
		entities, modErr := model.FindAll[po.OrderDispatchSchedule](ctx, dao.OrderDispatchSchedule, model.WithFields(
			dao.OrderDispatchSchedule.Id, dao.OrderDispatchSchedule.OrderId, dao.OrderDispatchSchedule.DispatchPolicy, dao.OrderDispatchSchedule.NextAt, dao.OrderDispatchSchedule.Version,
		), model.WithCondition(gdb.Map{
			model.WhereLTE(dao.OrderDispatchSchedule.NextAt): deadlineAt,
			model.WhereGTE(dao.OrderDispatchSchedule.NextAt): nextAt,
		}), model.WithConditionOr(gdb.Map{
			model.WhereGT(dao.OrderDispatchSchedule.Id):     id,
			model.WhereGT(dao.OrderDispatchSchedule.NextAt): nextAt,
		}), model.WithOmitNilCondition(), model.WithOrder(
			dao.OrderDispatchSchedule.NextAt, model.Asc,
		), model.WithOrder(
			dao.OrderDispatchSchedule.Id, model.Asc,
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

		id = entities[len(entities)-1].Id
		nextAt = entities[len(entities)-1].NextAt
	}

	return &dto.OrderDispatchScheduleOut{}, nil
}
