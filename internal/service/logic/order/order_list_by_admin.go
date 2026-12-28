package order

import (
	"context"

	"golang.org/x/sync/errgroup"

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

// ListByAdmin 管理员订单列表
//
// 参数:
//   - ctx: 上下文
//   - in.StartAt: 开始时间
//   - in.EndAt: 结束时间
//   - in.Keyword: 订单编号/名称/手机号码
//   - in.OrderType: 订单类型；MYSELF=给自己叫，FRIEND=帮朋友叫
//   - in.OrderSource: 订单来源；USER=用户下单，DRIVER=司机下单，ADMIN=后台下单，CHANNEL=渠道订单
//   - in.RegionID: 区域编号
//   - in.Status: 状态；DISPATCHING=派单中，ONGOING=进行中，UNPAID=未支付，COMPLETED=已完成，CANCELLED=已取消
//   - in.PageNo: 页码
//   - in.PageSize: 每页条数
//
// 返回:
//   - out.List: 列表
//   - out.TotalCount: 总数
//   - err: 错误
func (o *Order) ListByAdmin(ctx context.Context, in *dto.OrderListByAdminIn) (out *dto.OrderListByAdminOut, err error) {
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

	fields := []any{dao.Order.Id, dao.Order.OrderId, dao.Order.OrderType, dao.Order.OrderSource, dao.Order.RegionId, dao.Order.OrdererPhoneNumber, dao.Order.OrdererName, dao.Order.PassengerPhoneNumber, dao.Order.PassengerName, dao.Order.OriginAddress, dao.Order.DestinationAddress, dao.Order.DriverPhoneNumber, dao.Order.DriverName, dao.Order.PaymentType, dao.Order.TotalAmount, dao.Order.Status, dao.Order.CreatedAt}

	condition := gdb.Map{
		model.WhereBetween(dao.Order.CreatedAt): []*gtime.Time{startAt, endAt},
	}
	if in.OrderType != "" {
		condition[dao.Order.OrderType] = in.OrderType
	}
	if in.OrderSource != "" {
		condition[dao.Order.OrderSource] = in.OrderSource
	}
	if in.RegionID != "" {
		condition[dao.Order.RegionId] = in.RegionID
	}
	switch in.Status {
	case constant.OrderStatusDispatching:
		condition[dao.Order.Status] = []string{constant.OrderStatusCreated, constant.OrderStatusDispatching}
	case constant.OrderStatusOngoing:
		condition[dao.Order.Status] = []string{constant.OrderStatusAccepted, constant.OrderStatusGoingOrigin, constant.OrderStatusArrivedOrigin, constant.OrderStatusWaiting, constant.OrderStatusDriving, constant.OrderStatusArrivedDestination}
	case constant.OrderStatusCompleted:
		condition[dao.Order.Status] = constant.OrderStatusPaid
	case constant.OrderStatusUnpaid, constant.OrderStatusCancelled:
		condition[dao.Order.Status] = in.Status
	}

	conditionOr := gdb.Map{}
	if in.Keyword != "" {
		conditionOr[model.WhereLike(dao.Order.OrderId)] = "%" + in.Keyword + "%"
		conditionOr[model.WhereLike(dao.Order.OrdererPhoneNumber)] = "%" + in.Keyword + "%"
		conditionOr[model.WhereLike(dao.Order.OrdererName)] = "%" + in.Keyword + "%"
		conditionOr[model.WhereLike(dao.Order.PassengerPhoneNumber)] = "%" + in.Keyword + "%"
		conditionOr[model.WhereLike(dao.Order.PassengerName)] = "%" + in.Keyword + "%"
		conditionOr[model.WhereLike(dao.Order.DriverPhoneNumber)] = "%" + in.Keyword + "%"
		conditionOr[model.WhereLike(dao.Order.DriverName)] = "%" + in.Keyword + "%"
	}

	orderModel, err := model.FindModel[po.Order](ctx, dao.Order, model.WithFields(fields...), model.WithCondition(condition), model.WithConditionOr(conditionOr))
	if err != nil {
		return
	}

	models := []*gdb.Model{orderModel}

	if in.Status == "" || in.Status == constant.OrderStatusOngoing || in.Status == constant.OrderStatusUnpaid {
		status := condition[dao.Order.Status]

		entities, modErr := model.FindAll[po.OrderActive](ctx, dao.OrderActive, model.WithFields(
			dao.OrderActive.OrderId,
		), model.WithCondition(gdb.Map{
			dao.OrderActive.Status: status,
		}), model.WithOmitNilCondition())
		if modErr != nil {
			err = modErr
			return
		}

		monthOrderIDs := make(map[string][]string)
		otherOrderIDs := make([]string, 0)

		for _, entity := range entities {
			createdAt := util.ParseUnique(entity.OrderId)
			if !createdAt.IsZero() {
				if createdAt.Before(startAt) || createdAt.After(endAt) {
					month := createdAt.Format("Y-m")
					monthOrderIDs[month] = append(monthOrderIDs[month], entity.OrderId)
				}
			} else {
				otherOrderIDs = append(otherOrderIDs, entity.OrderId)
			}
		}

		condition = gdb.Map{
			dao.Order.Status: status,
			model.WhereNotBetween(dao.Order.CreatedAt): []*gtime.Time{startAt, endAt},
		}
		if in.OrderType != "" {
			condition[dao.Order.OrderType] = in.OrderType
		}
		if in.OrderSource != "" {
			condition[dao.Order.OrderSource] = in.OrderSource
		}
		if in.RegionID != "" {
			condition[dao.Order.RegionId] = in.RegionID
		}

		for month, orderIDs := range monthOrderIDs {
			monthStart := gtime.NewFromStrFormat(month, "Y-m")
			monthEnd := monthStart.AddDate(0, 1, 0)

			orderModel, err = model.FindModel[po.Order](ctx, dao.Order, model.WithFields(fields...), model.WithCondition(gdb.Map{
				dao.Order.OrderId:                   orderIDs,
				model.WhereGTE(dao.Order.CreatedAt): monthStart,
				model.WhereLT(dao.Order.CreatedAt):  monthEnd,
			}), model.WithCondition(condition), model.WithConditionOr(conditionOr), model.WithOmitNilCondition())
			if err != nil {
				return
			}
			models = append(models, orderModel)
		}

		if len(otherOrderIDs) > 0 {
			orderModel, err = model.FindModel[po.Order](ctx, dao.Order, model.WithFields(fields...), model.WithCondition(gdb.Map{
				dao.Order.OrderId: otherOrderIDs,
			}), model.WithCondition(condition), model.WithConditionOr(conditionOr), model.WithOmitNilCondition())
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

	list := make([]*dto.OrderItemByAdmin, len(entities))
	eg := &errgroup.Group{}
	eg.SetLimit(10)
	for i, entity := range entities {
		userPhoneNumber := entity.OrdererPhoneNumber
		userName := entity.OrdererName
		if entity.PaymentType == constant.PaymentTypePassenger {
			userPhoneNumber = entity.PassengerPhoneNumber
			userName = entity.PassengerName
		}

		list[i] = &dto.OrderItemByAdmin{
			OrderID:            entity.OrderId,
			OrderType:          entity.OrderType,
			OrderSource:        entity.OrderSource,
			UserPhoneNumber:    userPhoneNumber,
			UserName:           userName,
			OriginAddress:      entity.OriginAddress,
			DestinationAddress: entity.DestinationAddress,
			DriverPhoneNumber:  entity.DriverPhoneNumber,
			DriverName:         entity.DriverName,
			TotalAmount:        entity.TotalAmount,
			Status:             entity.Status,
			CreatedAt:          entity.CreatedAt,
		}

		eg.Go(func() (err error) {
			regionInfoOut, err := service.Region().InfoOrNil(ctx, &dto.RegionInfoIn{
				RegionID: entity.RegionId,
			})
			if err != nil {
				return
			}
			if regionInfoOut != nil {
				list[i].RegionName = regionInfoOut.RegionName
			}
			return
		})
	}
	if err = eg.Wait(); err != nil {
		return
	}

	return &dto.OrderListByAdminOut{
		List:       list,
		TotalCount: totalCount,
	}, nil
}
