package order

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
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

// ArrivedOriginByDriver 司机到达出发地
//
// 参数:
//   - ctx: 上下文
//   - in.DriverID: 司机编号
//   - in.OrderID: 订单编号
//   - in.Longitude: 经度
//   - in.Latitude: 纬度
//
// 返回:
// - out: 无
// - err: 错误
func (o *Order) ArrivedOriginByDriver(ctx context.Context, in *dto.OrderArrivedOriginByDriverIn) (out *dto.OrderArrivedOriginByDriverOut, err error) {
	orderInfoOut, err := service.Order().InfoByDriver(ctx, &dto.OrderInfoByDriverIn{
		DriverID: in.DriverID,
		OrderID:  in.OrderID,
	})
	if err != nil {
		return
	}
	if orderInfoOut.Status != constant.OrderStatusGoingOrigin {
		switch orderInfoOut.Status {
		case constant.OrderStatusArrivedOrigin:
			out = &dto.OrderArrivedOriginByDriverOut{}
		case constant.OrderStatusCancelled:
			err = errcode.New(errcode.ErrValidationFailed, "订单已取消")
		default:
			err = errcode.New(errcode.ErrValidationFailed, "订单状态无效")
		}
		return
	}

	driverInfoOut, err := service.Driver().Info(ctx, &dto.DriverInfoIn{
		DriverID: in.DriverID,
	})
	if err != nil {
		return
	}

	now := gtime.Now()

	if err = model.Transaction[po.Order](ctx, dao.Order, func(ctx context.Context, _ gdb.TX) (err error) {
		if err = model.UpdateOneOrFail[po.Order](ctx, dao.Order, &do.Order{
			Status:          constant.OrderStatusArrivedOrigin,
			ArrivedOriginAt: now,
			Version: gdb.Counter{
				Field: dao.Order.Version,
				Value: 1,
			},
		}, model.WithUK(gdb.Map{
			dao.Order.OrderId: in.OrderID,
		}), model.WithCondition(gdb.Map{
			dao.Order.DriverId: in.DriverID,
			dao.Order.Status:   orderInfoOut.Status,
			dao.Order.Version:  orderInfoOut.Version,
		})); err != nil {
			return
		}

		if _, err = model.UpdateOne[po.OrderActive](ctx, dao.OrderActive, &do.OrderActive{
			Status: constant.OrderStatusArrivedOrigin,
		}, model.WithUK(gdb.Map{
			dao.OrderActive.OrderId: in.OrderID,
		})); err != nil {
			return
		}

		if err = model.UpdateOneOrFail[po.OrderBilling](ctx, dao.OrderBilling, &do.OrderBilling{
			Version: gdb.Counter{
				Field: dao.OrderBilling.Version,
				Value: 1,
			},
		}, model.WithUK(gdb.Map{
			dao.OrderBilling.OrderId: in.OrderID,
		})); err != nil {
			return
		}

		if _, err = model.Insert[po.OrderLog](ctx, dao.OrderLog, &do.OrderLog{
			OrderId:      in.OrderID,
			OperatorId:   in.DriverID,
			OperatorType: constant.IdentityTypeDriver,
			OperatorName: driverInfoOut.Name,
			Content:      "到达出发地",
			Longitude:    in.Longitude,
			Latitude:     in.Latitude,
			CreatedAt:    now,
		}); err != nil {
			return
		}

		err = model.UpdateOneOrFail[po.DriverWork](ctx, dao.DriverWork, &do.DriverWork{
			Status: constant.DriverWorkStatusArrivedOrigin,
			Version: gdb.Counter{
				Field: dao.DriverWork.Version,
				Value: 1,
			},
		}, model.WithUK(gdb.Map{
			dao.DriverWork.DriverId: in.DriverID,
		}), model.WithCondition(gdb.Map{
			dao.DriverWork.OrderId: in.OrderID,
			dao.DriverWork.Status:  constant.DriverWorkStatusGoingOrigin,
		}))
		return
	}, model.WithTXRetries(1)); err != nil {
		if errcode.Is(err, errcode.ErrOperationFailed) {
			orderInfoOut, err = service.Order().InfoByDriver(ctx, &dto.OrderInfoByDriverIn{
				DriverID: in.DriverID,
				OrderID:  in.OrderID,
			})
			if err != nil {
				return
			}
			switch orderInfoOut.Status {
			case constant.OrderStatusArrivedOrigin:
				out = &dto.OrderArrivedOriginByDriverOut{}
			case constant.OrderStatusCancelled:
				err = errcode.New(errcode.ErrValidationFailed, "订单已取消")
			default:
				err = errcode.New(errcode.ErrOperationFailed, "到达出发地失败")
			}
		}
		return
	}

	if _, svcErr := service.Notice().UserOrderStatusChanged(ctx, &dto.NoticeUserOrderStatusChangedIn{
		UserID:  orderInfoOut.UserID,
		OrderID: in.OrderID,
		Status:  constant.OrderStatusArrivedOrigin,
	}); svcErr != nil {
		g.Log().Error(ctx, svcErr)
	}

	return &dto.OrderArrivedOriginByDriverOut{}, nil
}
