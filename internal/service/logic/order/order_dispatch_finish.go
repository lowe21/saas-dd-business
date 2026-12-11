package order

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/gtime"

	"github.com/lowe21/lxv/pkg/errcode"
	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/do"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// DispatchFinish 派单结束
//
// 参数:
//   - ctx: 上下文
//   - in.OrderID: 订单编号
//
// 返回:
//   - out: 无
//   - err: 错误
func (o *Order) DispatchFinish(ctx context.Context, in *dto.OrderDispatchFinishIn) (out *dto.OrderDispatchFinishOut, err error) {
	orderInfoOut, err := service.Order().Info(ctx, &dto.OrderInfoIn{
		OrderID: in.OrderID,
	})
	if err != nil {
		return
	}

	if err = model.Transaction[po.OrderDispatchSchedule](ctx, dao.OrderDispatchSchedule, func(ctx context.Context, _ gdb.TX) (err error) {
		entities, err := model.FindAll[po.OrderDispatchDriver](ctx, dao.OrderDispatchDriver, model.WithFields(
			dao.OrderDispatchDriver.Id, dao.OrderDispatchDriver.DriverId, dao.OrderDispatchDriver.Status, dao.OrderDispatchDriver.Version,
		), model.WithCondition(gdb.Map{
			dao.OrderDispatchDriver.OrderId: in.OrderID,
		}), model.WithOrder(
			dao.OrderDispatchDriver.Id, model.Asc,
		))
		if err != nil {
			return
		}

		for _, entity := range entities {
			condition := gdb.Map{
				dao.OrderDispatchDriver.Status:  entity.Status,
				dao.OrderDispatchDriver.Version: entity.Version,
			}
			isAccepted := entity.DriverId == orderInfoOut.DriverID && orderInfoOut.Status == constant.OrderStatusAccepted
			if isAccepted {
				condition[model.WhereGT(dao.OrderDispatchDriver.ExpiredAt)] = gtime.Now()
			}

			if err = model.DeleteOneOrFail[po.OrderDispatchDriver](ctx, dao.OrderDispatchDriver, model.WithUK(gdb.Map{
				dao.OrderDispatchDriver.OrderId:  in.OrderID,
				dao.OrderDispatchDriver.DriverId: entity.DriverId,
			}), model.WithCondition(condition)); err != nil {
				if errcode.Is(err, errcode.ErrOperationFailed) {
					if !isAccepted {
						continue
					}
				}
				return
			}

			if entity.Status == constant.OrderDispatchDriverStatusNotified && (orderInfoOut.DispatchPolicy == constant.OrderDispatchPolicySYSTEM || (orderInfoOut.DispatchPolicy == constant.OrderDispatchPolicyMIXED && entity.Id == entities[0].Id)) {
				if _, err = model.UpdateOne[po.DriverWork](ctx, dao.DriverWork, &do.DriverWork{
					Status:  constant.DriverWorkStatusIdle,
					Version: model.Increment(dao.DriverWork.Version, 1),
				}, model.WithUK(gdb.Map{
					dao.DriverWork.DriverId: entity.DriverId,
				}), model.WithCondition(gdb.Map{
					dao.DriverWork.OrderId: "",
					dao.DriverWork.Status:  constant.DriverWorkStatusPendingAccept,
				})); err != nil {
					return
				}
			}
		}

		_, err = model.DeleteOne[po.OrderDispatchSchedule](ctx, dao.OrderDispatchSchedule, model.WithUK(gdb.Map{
			dao.OrderDispatchSchedule.OrderId: in.OrderID,
		}))
		return
	}, model.WithTXRetries(1)); err != nil {
		return
	}

	return &dto.OrderDispatchFinishOut{}, nil
}
