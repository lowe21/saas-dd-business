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

// DrivingByDriver 司机行驶
//
// 参数:
//   - ctx: 上下文
//   - in.DriverID: 司机编号
//   - in.OrderID: 订单编号
//   - in.FrontPhoto: 车辆前面照片
//   - in.BackPhoto: 车辆后面照片
//   - in.LeftPhoto: 车辆左侧照片
//   - in.RightPhoto: 车辆右侧照片
//   - in.PlatePhoto: 车牌照片
//   - in.VinPhoto: 车架号照片
//   - in.DashboardPhoto: 仪表照片
//   - in.InteriorPhoto: 内饰照片
//   - in.TrunkPhoto: 后备箱照片
//   - in.Longitude: 经度
//   - in.Latitude: 纬度
//
// 返回:
//   - out: 无
//   - err: 错误
func (o *Order) DrivingByDriver(ctx context.Context, in *dto.OrderDrivingByDriverIn) (out *dto.OrderDrivingByDriverOut, err error) {
	defer func() {
		if err == nil && out == nil {
			out = &dto.OrderDrivingByDriverOut{}
		}
	}()

	orderInfoOut, err := service.Order().Info(ctx, &dto.OrderInfoIn{
		OrderID: in.OrderID,
	})
	if err != nil {
		return
	}
	if orderInfoOut.DriverID != in.DriverID {
		err = errcode.New(errcode.ErrNotFound, "订单不存在")
		return
	}
	if orderInfoOut.Status != constant.OrderStatusArrivedOrigin && orderInfoOut.Status != constant.OrderStatusWaiting {
		switch orderInfoOut.Status {
		case constant.OrderStatusDriving:
		case constant.OrderStatusCancelled:
			err = errcode.New(errcode.ErrValidationFailed, "订单已取消")
		default:
			err = errcode.New(errcode.ErrValidationFailed, "订单状态无效")
		}
		return
	}

	orderModeInfoOut, err := service.Order().ModeInfoOrNil(ctx, &dto.OrderModeInfoIn{
		ModeID: orderInfoOut.ModeID,
	})
	if err != nil {
		return
	}
	if orderModeInfoOut != nil {
		if orderModeInfoOut.IsUploadAroundPhoto && in.FrontPhoto == "" {
			err = errcode.New(errcode.ErrValidationFailed, "请上传车辆前面照片")
			return
		}
		if orderModeInfoOut.IsUploadAroundPhoto && in.BackPhoto == "" {
			err = errcode.New(errcode.ErrValidationFailed, "请上传车辆后面照片")
			return
		}
		if orderModeInfoOut.IsUploadAroundPhoto && in.LeftPhoto == "" {
			err = errcode.New(errcode.ErrValidationFailed, "请上传车辆左面照片")
			return
		}
		if orderModeInfoOut.IsUploadAroundPhoto && in.RightPhoto == "" {
			err = errcode.New(errcode.ErrValidationFailed, "请上传车辆右面照片")
			return
		}
		if orderModeInfoOut.IsUploadPlatePhoto && in.PlatePhoto == "" {
			err = errcode.New(errcode.ErrValidationFailed, "请上传车牌照片")
			return
		}
		if orderModeInfoOut.IsUploadVinPhoto && in.VinPhoto == "" {
			err = errcode.New(errcode.ErrValidationFailed, "请上传车架号照片")
			return
		}
		if orderModeInfoOut.IsUploadDashboardPhoto && in.DashboardPhoto == "" {
			err = errcode.New(errcode.ErrValidationFailed, "请上传仪表照片")
			return
		}
		if orderModeInfoOut.IsUploadInteriorPhoto && in.InteriorPhoto == "" {
			err = errcode.New(errcode.ErrValidationFailed, "请上传内饰照片")
			return
		}
		if orderModeInfoOut.IsUploadTrunkPhoto && in.TrunkPhoto == "" {
			err = errcode.New(errcode.ErrValidationFailed, "请上传后备箱照片")
			return
		}
	}

	now := gtime.Now()

	if err = model.Transaction[po.Order](ctx, dao.Order, func(ctx context.Context, _ gdb.TX) (err error) {
		if err = model.UpdateOneOrFail[po.Order](ctx, dao.Order, &do.Order{
			Status:    constant.OrderStatusDriving,
			DrivingAt: now,
			Version:   model.Increment(dao.Order.Version, 1),
		}, model.WithUK(gdb.Map{
			dao.Order.OrderId: in.OrderID,
		}), model.WithCondition(gdb.Map{
			dao.Order.DriverId: orderInfoOut.DriverID,
			dao.Order.Status:   orderInfoOut.Status,
			dao.Order.Version:  orderInfoOut.Version,
		})); err != nil {
			return
		}

		if err = model.UpdateOneOrFail[po.OrderActive](ctx, dao.OrderActive, &do.OrderActive{
			Status: constant.OrderStatusDriving,
		}, model.WithUK(gdb.Map{
			dao.OrderActive.OrderId: in.OrderID,
		})); err != nil {
			return
		}

		if err = model.UpdateOneOrFail[po.OrderBilling](ctx, dao.OrderBilling, &do.OrderBilling{
			Version: model.Increment(dao.OrderBilling.Version, 1),
		}, model.WithUK(gdb.Map{
			dao.OrderBilling.OrderId: in.OrderID,
		})); err != nil {
			return
		}

		if err = model.UpdateOneOrFail[po.OrderBillingSchedule](ctx, dao.OrderBillingSchedule, &do.OrderBillingSchedule{
			NextAt:  now,
			Version: model.Increment(dao.OrderBillingSchedule.Version, 1),
		}, model.WithUK(gdb.Map{
			dao.OrderBillingSchedule.OrderId: in.OrderID,
		})); err != nil {
			return
		}

		if err = model.UpdateOneOrFail[po.DriverWork](ctx, dao.DriverWork, &do.DriverWork{
			Status:  constant.DriverWorkStatusDriving,
			Version: model.Increment(dao.DriverWork.Version, 1),
		}, model.WithUK(gdb.Map{
			dao.DriverWork.DriverId: in.DriverID,
		}), model.WithCondition(gdb.Map{
			dao.DriverWork.OrderId: in.OrderID,
			dao.DriverWork.Status:  []string{constant.DriverWorkStatusArrivedOrigin, constant.DriverWorkStatusWaiting},
		})); err != nil {
			return
		}

		if _, err = model.Insert[po.OrderLog](ctx, dao.OrderLog, &do.OrderLog{
			OrderId:      in.OrderID,
			OperatorId:   in.DriverID,
			OperatorType: constant.IdentityTypeDriver,
			OperatorName: orderInfoOut.DriverName,
			Content:      "行驶中",
			Longitude:    in.Longitude,
			Latitude:     in.Latitude,
			CreatedAt:    now,
		}); err != nil {
			return
		}

		if _, err = model.Insert[po.OrderPhoto](ctx, dao.OrderPhoto, &do.OrderPhoto{
			OrderId:              in.OrderID,
			BeforeFrontPhoto:     in.FrontPhoto,
			BeforeBackPhoto:      in.BackPhoto,
			BeforeLeftPhoto:      in.LeftPhoto,
			BeforeRightPhoto:     in.RightPhoto,
			BeforePlatePhoto:     in.PlatePhoto,
			BeforeVinPhoto:       in.VinPhoto,
			BeforeDashboardPhoto: in.DashboardPhoto,
			BeforeInteriorPhoto:  in.InteriorPhoto,
			BeforeTrunkPhoto:     in.TrunkPhoto,
			CreatedAt:            now,
		}, model.WithInvalidateUK(gdb.Map{
			dao.OrderPhoto.OrderId: in.OrderID,
		})); err != nil {
			return
		}

		if _, err = model.Insert[po.OrderTrack](ctx, dao.OrderTrack, &do.OrderTrack{
			OrderId:   in.OrderID,
			Longitude: in.Longitude,
			Latitude:  in.Latitude,
			Timestamp: now.TimestampMilli(),
			CreatedAt: now,
		}, model.WithInvalidateUK(gdb.Map{
			dao.OrderTrack.OrderId: in.OrderID,
		})); err != nil {
			return
		}

		for _, fileID := range []string{in.FrontPhoto, in.BackPhoto, in.LeftPhoto, in.RightPhoto, in.PlatePhoto, in.VinPhoto, in.DashboardPhoto, in.InteriorPhoto, in.TrunkPhoto} {
			if fileID == "" {
				continue
			}
			if _, err = model.UpdateOne[po.File](ctx, dao.File, &do.File{
				IsUsed: true,
			}, model.WithUK(gdb.Map{
				dao.File.FileId: fileID,
			})); err != nil {
				return
			}
		}
		return
	}, model.WithTXRetries(1)); err != nil {
		if errcode.Is(err, errcode.ErrOperationFailed) {
			orderInfoOut, err = service.Order().Info(ctx, &dto.OrderInfoIn{
				OrderID: in.OrderID,
			})
			if err == nil {
				switch orderInfoOut.Status {
				case constant.OrderStatusDriving:
				case constant.OrderStatusCancelled:
					err = errcode.New(errcode.ErrValidationFailed, "订单已取消")
				default:
					err = errcode.ErrOperationFailed
				}
			}
		}
		return
	}

	if _, svcErr := service.MQ().OrderBilling(ctx, &dto.MQOrderBillingIn{
		OrderID: in.OrderID,
	}); svcErr != nil {
		g.Log().Error(ctx, svcErr)
	}

	if _, svcErr := service.Notice().UserOrderStatusChanged(ctx, &dto.NoticeUserOrderStatusChangedIn{
		UserID:  orderInfoOut.UserID,
		OrderID: in.OrderID,
		Status:  constant.OrderStatusDriving,
	}); svcErr != nil {
		g.Log().Error(ctx, svcErr)
	}

	return &dto.OrderDrivingByDriverOut{}, nil
}
