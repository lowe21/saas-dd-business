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
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
	"saas-dd-business/util"
)

// ListByUser 用户订单列表
//
// 参数:
//   - ctx: 上下文
//   - in.UserID: 用户编号
//   - in.StartAt: 开始时间
//   - in.EndAt: 结束时间
//   - in.Status: 状态；ONGOING=进行中，COMPLETED=已完成，CANCELLED=已取消
//   - in.PageNo: 页码
//   - in.PageSize: 每页条数
//
// 返回:
//   - out.List: 列表
//   - out.TotalCount: 总数
//   - err: 错误
func (o *Order) ListByUser(ctx context.Context, in *dto.OrderListByUserIn) (out *dto.OrderListByUserOut, err error) {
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

	condition := gdb.Map{
		dao.Order.UserId: in.UserID,
	}
	switch in.Status {
	case constant.OrderStatusOngoing:
		condition[dao.Order.Status] = []string{constant.OrderStatusCreated, constant.OrderStatusDispatching, constant.OrderStatusAccepted, constant.OrderStatusGoingOrigin, constant.OrderStatusArrivedOrigin, constant.OrderStatusWaiting, constant.OrderStatusDriving, constant.OrderStatusWaitingMidway, constant.OrderStatusArrivedDestination, constant.OrderStatusUnpaid}
	case constant.OrderStatusCompleted:
		condition[dao.Order.Status] = constant.OrderStatusPaid
	case constant.OrderStatusCancelled:
		condition[dao.Order.Status] = constant.OrderStatusCancelled
	}

	conditionOr := gdb.Map{
		model.WhereBetween(dao.Order.CreatedAt): []*gtime.Time{startAt, endAt},
	}
	if in.Status == "" || in.Status == constant.OrderStatusOngoing {
		userOrderCurrentOut, svcErr := service.User().OrderCurrent(ctx, &dto.UserOrderCurrentIn{
			UserID: in.UserID,
		})
		if svcErr != nil {
			err = svcErr
			return
		}
		if userOrderCurrentOut.OrderID != "" {
			if orderCreatedAt := util.ParseUnique(userOrderCurrentOut.OrderID); !orderCreatedAt.IsZero() {
				if orderCreatedAt.Before(startAt) || orderCreatedAt.After(endAt) {
					conditionOr[model.WhereEqual(dao.Order.OrderId)+" AND "+model.WhereBetween(dao.Order.CreatedAt)] = []any{userOrderCurrentOut.OrderID, orderCreatedAt.StartOfMinute(), orderCreatedAt.EndOfMinute()}
				}
			} else {
				conditionOr[dao.Order.OrderId] = userOrderCurrentOut.OrderID
			}
		}
	}

	entities, totalCount, err := model.FindList[po.Order](ctx, dao.Order, model.WithFields(
		dao.Order.OrderId, dao.Order.OriginAddress, dao.Order.DestinationAddress, dao.Order.TotalAmount, dao.Order.Status, dao.Order.CreatedAt,
	), model.WithCondition(condition), model.WithConditionOr(conditionOr), model.WithOrder(
		dao.Order.Id, model.Desc,
	), model.WithPage(in.PageNo), model.WithLimit(in.PageSize))
	if err != nil {
		return
	}

	list := make([]*dto.OrderItemByUser, len(entities))

	for i, entity := range entities {
		list[i] = &dto.OrderItemByUser{
			OrderID:            entity.OrderId,
			OriginAddress:      entity.OriginAddress,
			DestinationAddress: entity.DestinationAddress,
			TotalAmount:        entity.TotalAmount,
			Status:             entity.Status,
			CreatedAt:          entity.CreatedAt,
		}
	}

	return &dto.OrderListByUserOut{
		List:       list,
		TotalCount: totalCount,
	}, nil
}
