package order

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/do"
	"saas-dd-business/internal/dao/po"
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
	entities, err := model.FindAll[po.OrderDispatchDriver](ctx, dao.OrderDispatchDriver, model.WithFields(
		dao.OrderDispatchDriver.DriverId, dao.OrderDispatchDriver.Status,
	), model.WithCondition(gdb.Map{
		dao.OrderDispatchDriver.OrderId: in.OrderID,
	}))
	if err != nil {
		return
	}

	if err = model.Transaction[po.OrderDispatch](ctx, dao.OrderDispatch, func(ctx context.Context, _ gdb.TX) (err error) {
		for _, entity := range entities {
			if entity.Status == constant.OrderDispatchDriverStatusNotified {
				if _, err = model.UpdateOne[po.DriverWork](ctx, dao.DriverWork, &do.DriverWork{
					Status: constant.DriverWorkStatusIdle,
					Version: gdb.Counter{
						Field: dao.DriverWork.Version,
						Value: 1,
					},
				}, model.WithUK(gdb.Map{
					dao.DriverWork.DriverId: entity.DriverId,
				}), model.WithCondition(gdb.Map{
					dao.DriverWork.OrderId: "",
					dao.DriverWork.Status:  constant.DriverWorkStatusWaitingAccept,
				})); err != nil {
					return
				}
			}

			if _, err = model.DeleteOne[po.OrderDispatchDriver](ctx, dao.OrderDispatchDriver, model.WithUK(gdb.Map{
				dao.OrderDispatchDriver.OrderId:  in.OrderID,
				dao.OrderDispatchDriver.DriverId: entity.DriverId,
			})); err != nil {
				return
			}
		}

		_, err = model.DeleteOne[po.OrderDispatch](ctx, dao.OrderDispatch, model.WithUK(gdb.Map{
			dao.OrderDispatch.OrderId: in.OrderID,
		}))
		return
	}); err != nil {
		return
	}

	return &dto.OrderDispatchFinishOut{}, nil
}
