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
	orderID := ""
	nextAt := gtime.New()
	deadlineAt := gtime.Now().Add(-constant.OrderBillingFallbackDelay)

	for {
		condition := gdb.Map{
			model.WhereLTE(dao.OrderBillingSchedule.NextAt): deadlineAt,
		}
		conditionOr := gdb.Map{}
		if orderID != "" {
			condition[model.WhereGTE(dao.OrderBillingSchedule.NextAt)] = nextAt
			conditionOr[model.WhereGT(dao.OrderBillingSchedule.OrderId)] = orderID
			conditionOr[model.WhereGT(dao.OrderBillingSchedule.NextAt)] = nextAt
		}

		entities, modErr := model.FindAll[po.OrderBillingSchedule](ctx, dao.OrderBillingSchedule, model.WithFields(
			dao.OrderBillingSchedule.OrderId, dao.OrderBillingSchedule.NextAt,
		), model.WithCondition(condition), model.WithConditionOr(conditionOr), model.WithOrder(
			dao.OrderBillingSchedule.NextAt, model.Asc,
		), model.WithOrder(
			dao.OrderBillingSchedule.OrderId, model.Asc,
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

		index := len(entities) - 1
		orderID = entities[index].OrderId
		nextAt = entities[index].NextAt
	}

	return &dto.OrderBillingScheduleOut{}, nil
}
