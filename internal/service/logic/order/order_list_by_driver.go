package order

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/gtime"

	"github.com/lowe21/lxv/pkg/errcode"
	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service/dto"
	"saas-dd-business/util"
)

// ListByDriver 司机订单列表
//
// 参数:
//   - ctx: 上下文
//   - in.DriverID: 司机编号
//   - in.StartAt: 开始时间
//   - in.EndAt: 结束时间
//   - in.Status: 状态；ONGOING=进行中，UNPAID=未支付，COMPLETED=已完成，CANCELLED=已取消
//   - in.PageNo: 页码
//   - in.PageSize: 每页条数
//
// 返回:
//   - out.List: 列表
//   - out.TotalCount: 总数
//   - err: 错误
func (o *Order) ListByDriver(ctx context.Context, in *dto.OrderListByDriverIn) (out *dto.OrderListByDriverOut, err error) {
	now := gtime.Now()
	startAt := now.AddDate(0, -6, 0).StartOfDay()
	endAt := now.EndOfDay()
	if in.StartAt != nil && !in.StartAt.IsZero() && in.EndAt != nil && !in.EndAt.IsZero() {
		if in.EndAt.After(in.StartAt.AddDate(0, 6, 0)) {
			err = errcode.New(errcode.ErrValidationFailed, "查询跨度不能超过6个月")
			return
		}
		startAt = in.StartAt.StartOfDay()
		endAt = in.EndAt.EndOfDay()
	}

	fields := []any{dao.Order.Id, dao.Order.OrderId, dao.Order.OriginAddress, dao.Order.DestinationAddress, dao.Order.TotalAmount, dao.Order.Status, dao.Order.CreatedAt}

	condition := gdb.Map{
		dao.Order.DriverId:                      in.DriverID,
		model.WhereBetween(dao.Order.CreatedAt): []*gtime.Time{startAt, endAt},
	}
	switch in.Status {
	case constant.OrderStatusOngoing:
		condition[dao.Order.Status] = []string{constant.OrderStatusAccepted, constant.OrderStatusGoingOrigin, constant.OrderStatusArrivedOrigin, constant.OrderStatusWaiting, constant.OrderStatusDriving, constant.OrderStatusWaitingMidway, constant.OrderStatusArrivedDestination}
	case constant.OrderStatusUnpaid:
		condition[dao.Order.Status] = constant.OrderStatusUnpaid
	case constant.OrderStatusCompleted:
		condition[dao.Order.Status] = constant.OrderStatusPaid
	case constant.OrderStatusCancelled:
		condition[dao.Order.Status] = constant.OrderStatusCancelled
	}

	orderModel, err := model.FindModel[po.Order](ctx, dao.Order, model.WithFields(fields...), model.WithCondition(condition))
	if err != nil {
		return
	}

	models := []*gdb.Model{orderModel}

	if in.Status == "" || in.Status == constant.OrderStatusOngoing || in.Status == constant.OrderStatusUnpaid {
		status := condition[dao.Order.Status]

		entities, modErr := model.FindAll[po.OrderActive](ctx, dao.OrderActive, model.WithFields(dao.OrderActive.OrderId), model.WithCondition(gdb.Map{
			dao.OrderActive.DriverId: in.DriverID,
			dao.OrderActive.Status:   status,
		}), model.WithOmitNilCondition())
		if modErr != nil {
			err = modErr
			return
		}

		monthOrderIDs := make(map[string][]string)
		otherOrderIDs := make([]string, 0)

		for _, entity := range entities {
			orderCreatedAt := util.ParseUnique(entity.OrderId)
			if !orderCreatedAt.IsZero() {
				if orderCreatedAt.Before(startAt) || orderCreatedAt.After(endAt) {
					month := orderCreatedAt.Format("Y-m")
					monthOrderIDs[month] = append(monthOrderIDs[month], entity.OrderId)
				}
			} else {
				otherOrderIDs = append(otherOrderIDs, entity.OrderId)
			}
		}

		for month, orderIDs := range monthOrderIDs {
			monthStart := gtime.NewFromStrFormat(month, "Y-m")
			monthEnd := monthStart.AddDate(0, 1, 0)

			orderModel, err = model.FindModel[po.Order](ctx, dao.Order, model.WithFields(fields...), model.WithCondition(gdb.Map{
				dao.Order.OrderId:                          orderIDs,
				dao.Order.DriverId:                         in.DriverID,
				dao.Order.Status:                           status,
				model.WhereNotBetween(dao.Order.CreatedAt): []*gtime.Time{startAt, endAt},
				model.WhereGTE(dao.Order.CreatedAt):        monthStart,
				model.WhereLT(dao.Order.CreatedAt):         monthEnd,
			}), model.WithOmitNilCondition())
			if err != nil {
				return
			}
			models = append(models, orderModel)
		}

		if len(otherOrderIDs) > 0 {
			orderModel, err = model.FindModel[po.Order](ctx, dao.Order, model.WithFields(fields...), model.WithCondition(gdb.Map{
				dao.Order.OrderId:                          otherOrderIDs,
				dao.Order.DriverId:                         in.DriverID,
				dao.Order.Status:                           status,
				model.WhereNotBetween(dao.Order.CreatedAt): []*gtime.Time{startAt, endAt},
			}), model.WithOmitNilCondition())
			if err != nil {
				return
			}
			models = append(models, orderModel)
		}
	}

	entities, totalCount, err := model.FindListUnionAll[po.Order](ctx, dao.Order, models, model.WithOrder(
		dao.Order.Id, model.Desc,
	), model.WithPage(in.PageNo), model.WithLimit(in.PageSize))
	if err != nil {
		return
	}

	list := make([]*dto.OrderItemByDriver, len(entities))

	for i, entity := range entities {
		list[i] = &dto.OrderItemByDriver{
			OrderID:            entity.OrderId,
			OriginAddress:      entity.OriginAddress,
			DestinationAddress: entity.DestinationAddress,
			TotalAmount:        entity.TotalAmount,
			Status:             entity.Status,
			CreatedAt:          entity.CreatedAt,
		}
	}

	return &dto.OrderListByDriverOut{
		List:       list,
		TotalCount: totalCount,
	}, nil
}
