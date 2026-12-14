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

// BillingSchedule 订单计费调度
//
// 参数:
//   - ctx: 上下文
//   - in: 无
//
// 返回:
//   - out: 无
//   - err: 错误
func (o *Order) BillingSchedule(ctx context.Context, _ *dto.OrderBillingScheduleIn) (out *dto.OrderBillingScheduleOut, err error) {
	id := uint64(0)
	nextAt := (*gtime.Time)(nil)
	deadlineAt := gtime.Now().Add(-constant.OrderBillingFallbackDelay)

	for {
		entities, modErr := model.FindAll[po.OrderBillingSchedule](ctx, dao.OrderBillingSchedule, model.WithFields(
			dao.OrderBillingSchedule.Id, dao.OrderBillingSchedule.OrderId, dao.OrderBillingSchedule.NextAt,
		), model.WithCondition(gdb.Map{
			model.WhereLTE(dao.OrderBillingSchedule.NextAt): deadlineAt,
			model.WhereGTE(dao.OrderBillingSchedule.NextAt): nextAt,
		}), model.WithConditionOr(gdb.Map{
			model.WhereGT(dao.OrderBillingSchedule.Id):     id,
			model.WhereGT(dao.OrderBillingSchedule.NextAt): nextAt,
		}), model.WithOmitNilCondition(), model.WithOrder(
			dao.OrderBillingSchedule.NextAt, model.Asc,
		), model.WithOrder(
			dao.OrderBillingSchedule.Id, model.Asc,
		), model.WithLimit(constant.OrderBillingLimit))
		if modErr != nil {
			err = modErr
			return
		}
		if len(entities) == 0 {
			break
		}

		for _, entity := range entities {
			if _, svcErr := service.MQ().OrderBilling(ctx, &dto.MQOrderBillingIn{
				OrderID: entity.OrderId,
			}); svcErr != nil {
				g.Log().Error(ctx, svcErr)
			}
		}

		id = entities[len(entities)-1].Id
		nextAt = entities[len(entities)-1].NextAt
	}

	return &dto.OrderBillingScheduleOut{}, nil
}
