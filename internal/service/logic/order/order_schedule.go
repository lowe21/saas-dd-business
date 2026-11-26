package order

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/do"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// Schedule 订单调度
//
// 参数:
//   - ctx: 上下文
//   - in: 无
//
// 返回:
//   - out: 无
//   - err: 错误
func (o *Order) Schedule(ctx context.Context, _ *dto.OrderScheduleIn) (out *dto.OrderScheduleOut, err error) {
	now := gtime.Now()

	entities, err := model.FindAll[po.OrderDispatch](ctx, dao.OrderDispatch, model.WithFields(
		dao.OrderDispatch.OrderId, dao.OrderDispatch.NextAt, dao.OrderDispatch.DeadlineAt, dao.OrderDispatch.Version,
	), model.WithCondition(gdb.Map{
		model.WhereLTE(dao.OrderDispatch.NextAt): now,
	}), model.WithOrder(
		dao.OrderDispatch.NextAt, model.Asc,
	), model.WithLimit(constant.OrderDispatchLimit))
	if err != nil {
		return
	}

	for _, entity := range entities {
		now = gtime.Now()
		nextAt := now.Add(constant.OrderDispatchLease)
		version := entity.Version + 1

		if modErr := model.UpdateOneOrFail[po.OrderDispatch](ctx, dao.OrderDispatch, &do.OrderDispatch{
			NextAt:  nextAt,
			Version: version,
		}, model.WithUK(gdb.Map{
			dao.OrderDispatch.OrderId: entity.OrderId,
		}), model.WithCondition(gdb.Map{
			model.WhereLTE(dao.OrderDispatch.NextAt): now,
			dao.OrderDispatch.Version:                entity.Version,
		})); modErr != nil {
			continue
		}

		if !entity.DeadlineAt.After(now) {
			if _, svcErr := service.MQ().OrderCancel(ctx, &dto.MQOrderCancelIn{
				OrderID:      entity.OrderId,
				CancelReason: "派单超时",
				Version:      version,
			}); svcErr != nil {
				g.Log().Error(ctx, svcErr)
			}
			continue
		}

		if _, svcErr := service.MQ().OrderDispatch(ctx, &dto.MQOrderDispatchIn{
			OrderID: entity.OrderId,
			Version: version,
		}); svcErr != nil {
			g.Log().Error(ctx, svcErr)
		}
	}

	return &dto.OrderScheduleOut{}, nil
}
