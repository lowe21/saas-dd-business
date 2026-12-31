package order

import (
	"context"
	"fmt"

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
	"saas-dd-business/util"
)

// ConfirmFeeByDriver 确认订单费用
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
//   - in.OtherFee: 其他费用；单位：元
//   - in.FeeDescribe: 费用描述
//   - in.PaymentMethod: 支付方式；ONLINE=线上支付，OFFLINE=线下支付
//
// 返回:
//   - out: 无
//   - err: 错误
func (o *Order) ConfirmFeeByDriver(ctx context.Context, in *dto.OrderConfirmFeeByDriverIn) (out *dto.OrderConfirmFeeByDriverOut, err error) {
	defer func() {
		if err == nil && out == nil {
			out = &dto.OrderConfirmFeeByDriverOut{}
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
	if orderInfoOut.Status != constant.OrderStatusArrivedDestination {
		switch orderInfoOut.Status {
		case constant.OrderStatusUnpaid:
			err = errcode.New(errcode.ErrValidationFailed, "订单费用已确认")
		case constant.OrderStatusPaid:
			err = errcode.New(errcode.ErrValidationFailed, "订单已完成")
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

	orderBillingInfoOut, err := service.Order().BillingInfo(ctx, &dto.OrderBillingInfoIn{
		OrderID: in.OrderID,
	})
	if err != nil {
		return
	}

	driverInfoOut, err := service.Driver().Info(ctx, &dto.DriverInfoIn{
		DriverID: in.DriverID,
	})
	if err != nil {
		return
	}

	driverEmploymentSignupInfoOut, err := service.Driver().EmploymentSignupInfo(ctx, &dto.DriverEmploymentSignupInfoIn{
		DriverID: in.DriverID,
		RegionID: orderInfoOut.RegionID,
	})
	if err != nil {
		return
	}

	feeDetails := orderBillingInfoOut.FeeDetails
	orderAmount := orderBillingInfoOut.TotalAmount
	totalAmount := orderBillingInfoOut.TotalAmount
	if in.OtherFee > 0 {
		feeDetails = append(feeDetails, &dto.OrderBillingFeeItem{
			FeeCode:     constant.FeeCodeOtherFee,
			FeeName:     "其他费用",
			FeeAmount:   in.OtherFee,
			FeeDescribe: in.FeeDescribe,
		})
		totalAmount = util.DecimalAdd(totalAmount, in.OtherFee)
	}
	commissionRatio := driverEmploymentSignupInfoOut.CommissionRatio
	commissionFee := driverEmploymentSignupInfoOut.CommissionFee
	extraCommissionRatio := 0.00
	extraCommissionFee := 0.00
	if orderModeInfoOut != nil {
		for _, extraCommission := range orderModeInfoOut.ExtraCommissions {
			if extraCommission.EmploymentType == driverEmploymentSignupInfoOut.EmploymentType {
				extraCommissionRatio = extraCommission.CommissionRatio
				extraCommissionFee = extraCommission.CommissionFee
				break
			}
		}
	}
	commissionAmount := util.DecimalRound(util.DecimalAdd(util.DecimalDiv(util.DecimalMul(orderAmount, util.DecimalAdd(commissionRatio, extraCommissionRatio)), 100), util.DecimalAdd(commissionFee, extraCommissionFee)), 2)
	status := constant.OrderStatusUnpaid
	if totalAmount <= 0 || in.PaymentMethod == constant.PaymentMethodOffline {
		status = constant.OrderStatusPaid
	}

	if err = model.Transaction[po.Order](ctx, dao.Order, func(ctx context.Context, _ gdb.TX) (err error) {
		now := gtime.Now()
		paymentAmount := 0.00
		incomeAmount := 0.00
		paidAt := gtime.New()
		if status == constant.OrderStatusPaid {
			paymentAmount = totalAmount
			incomeAmount = util.DecimalSub(totalAmount, commissionAmount)
			paidAt = now
		}

		if err = model.UpdateOneOrFail[po.Order](ctx, dao.Order, &do.Order{
			PaymentMethod: in.PaymentMethod,
			PaymentAmount: paymentAmount,
			OrderAmount:   orderAmount,
			TotalAmount:   totalAmount,
			Status:        status,
			PaidAt:        paidAt,
			Version:       model.Increment(dao.Order.Version, 1),
		}, model.WithUK(gdb.Map{
			dao.Order.OrderId: in.OrderID,
		}), model.WithCondition(gdb.Map{
			dao.Order.DriverId: orderInfoOut.DriverID,
			dao.Order.Status:   orderInfoOut.Status,
			dao.Order.Version:  orderInfoOut.Version,
		})); err != nil {
			return
		}

		if in.OtherFee > 0 {
			if err = model.UpdateOneOrFail[po.OrderBilling](ctx, dao.OrderBilling, &do.OrderBilling{
				FeeDetails:  feeDetails,
				TotalAmount: totalAmount,
				Version:     model.Increment(dao.OrderBilling.Version, 1),
			}, model.WithUK(gdb.Map{
				dao.OrderBilling.OrderId: in.OrderID,
			}), model.WithCondition(gdb.Map{
				dao.OrderBilling.Version: orderBillingInfoOut.Version,
			})); err != nil {
				return
			}
		}

		if err = model.UpdateOneOrFail[po.OrderPhoto](ctx, dao.OrderPhoto, &do.OrderPhoto{
			AfterFrontPhoto:     in.FrontPhoto,
			AfterBackPhoto:      in.BackPhoto,
			AfterLeftPhoto:      in.LeftPhoto,
			AfterRightPhoto:     in.RightPhoto,
			AfterPlatePhoto:     in.PlatePhoto,
			AfterVinPhoto:       in.VinPhoto,
			AfterDashboardPhoto: in.DashboardPhoto,
			AfterInteriorPhoto:  in.InteriorPhoto,
			AfterTrunkPhoto:     in.TrunkPhoto,
		}, model.WithUK(gdb.Map{
			dao.OrderPhoto.OrderId: in.OrderID,
		})); err != nil {
			return
		}

		if status == constant.OrderStatusPaid {
			if err = model.UpdateOneOrFail[po.UserAccount](ctx, dao.UserAccount, &do.UserAccount{
				TotalOrderCount:    model.Increment(dao.UserAccount.TotalOrderCount, 1),
				TotalPaymentAmount: model.Increment(dao.UserAccount.TotalPaymentAmount, paymentAmount),
			}, model.WithUK(gdb.Map{
				dao.UserAccount.UserId: orderInfoOut.UserID,
			})); err != nil {
				return
			}

			if err = model.UpdateOneOrFail[po.UserOrderCurrent](ctx, dao.UserOrderCurrent, &do.UserOrderCurrent{
				OrderId: "",
				Version: model.Increment(dao.UserOrderCurrent.Version, 1),
			}, model.WithUK(gdb.Map{
				dao.UserOrderCurrent.UserId: orderInfoOut.UserID,
			}), model.WithCondition(gdb.Map{
				dao.UserOrderCurrent.OrderId: in.OrderID,
			})); err != nil {
				return
			}

			if err = model.UpdateOneOrFail[po.DriverAccount](ctx, dao.DriverAccount, &do.DriverAccount{
				Balance:           model.Increment(dao.DriverAccount.Balance, -commissionAmount),
				TotalOrderCount:   model.Increment(dao.DriverAccount.TotalOrderCount, 1),
				TotalIncomeAmount: model.Increment(dao.DriverAccount.TotalIncomeAmount, incomeAmount),
				Version:           model.Increment(dao.DriverAccount.Version, 1),
			}, model.WithUK(gdb.Map{
				dao.DriverAccount.DriverId: in.DriverID,
			})); err != nil {
				return
			}

			if commissionAmount != 0 {
				if _, err = model.Insert[po.DriverAccountLog](ctx, dao.DriverAccountLog, &do.DriverAccountLog{
					DriverId:     in.DriverID,
					OperatorType: constant.IdentityTypeSystem,
					OperatorName: "系统",
					Type:         constant.DriverAccountLogTypeOrderCommission,
					Amount:       -commissionAmount,
					Describe:     "订单抽成",
					RelatedId:    in.OrderID,
					CreatedAt:    now,
				}); err != nil {
					return
				}
			}

			if _, err = model.DeleteOne[po.OrderActive](ctx, dao.OrderActive, model.WithUK(gdb.Map{
				dao.OrderActive.OrderId: in.OrderID,
			})); err != nil {
				return
			}
		} else {
			if err = model.UpdateOneOrFail[po.OrderActive](ctx, dao.OrderActive, &do.OrderActive{
				Status: status,
			}, model.WithUK(gdb.Map{
				dao.OrderActive.OrderId: in.OrderID,
			})); err != nil {
				return
			}
		}

		if err = model.UpdateOneOrFail[po.Driver](ctx, dao.Driver, &do.Driver{
			ServiceCount: model.Increment(dao.Driver.ServiceCount, 1),
			Version:      model.Increment(dao.Driver.Version, 1),
		}, model.WithUK(gdb.Map{
			dao.Driver.DriverId: in.DriverID,
		}), model.WithInvalidateUK(gdb.Map{
			dao.Driver.PhoneNumber: driverInfoOut.PhoneNumber,
		})); err != nil {
			return
		}

		if err = model.UpdateOneOrFail[po.DriverWork](ctx, dao.DriverWork, &do.DriverWork{
			OrderId: "",
			Status:  constant.DriverWorkStatusIdle,
			Version: model.Increment(dao.DriverWork.Version, 1),
		}, model.WithUK(gdb.Map{
			dao.DriverWork.DriverId: in.DriverID,
		}), model.WithCondition(gdb.Map{
			dao.DriverWork.OrderId: in.OrderID,
			dao.DriverWork.Status:  constant.DriverWorkStatusArrivedDestination,
		})); err != nil {
			return
		}

		if _, err = model.Insert[po.OrderCommission](ctx, dao.OrderCommission, &do.OrderCommission{
			OrderId:              in.OrderID,
			CommissionRatio:      commissionRatio,
			CommissionFee:        commissionFee,
			ExtraCommissionRatio: extraCommissionRatio,
			ExtraCommissionFee:   extraCommissionFee,
			CommissionAmount:     commissionAmount,
			CreatedAt:            now,
		}); err != nil {
			return
		}

		paymentMethod := "线上"
		if in.PaymentMethod == constant.PaymentMethodOffline {
			paymentMethod = "线下"
		}

		if _, err = model.Insert[po.OrderLog](ctx, dao.OrderLog, &do.OrderLog{
			OrderId:      in.OrderID,
			OperatorId:   in.DriverID,
			OperatorType: constant.IdentityTypeDriver,
			OperatorName: orderInfoOut.DriverName,
			Content:      fmt.Sprintf("确认订单费用，总金额：%.2f，支付方式：%s", totalAmount, paymentMethod),
			CreatedAt:    now,
		}); err != nil {
			return
		}

		if status == constant.OrderStatusPaid {
			if _, err = model.Insert[po.OrderLog](ctx, dao.OrderLog, &do.OrderLog{
				OrderId:      in.OrderID,
				OperatorType: constant.IdentityTypeSystem,
				OperatorName: "系统",
				Content:      "订单完成",
			}); err != nil {
				return
			}
		}

		if _, err = model.Insert[po.DriverStatisticsDaily](ctx, dao.DriverStatisticsDaily, &do.DriverStatisticsDaily{
			DriverId:     in.DriverID,
			Date:         now,
			OrderCount:   1,
			IncomeAmount: incomeAmount,
			CreatedAt:    now,
		}, model.WithInvalidateUK(gdb.Map{
			dao.DriverStatisticsDaily.DriverId: in.DriverID,
			dao.DriverStatisticsDaily.Date:     now.Format("Y-m-d"),
		}), model.WithDuplicate(gdb.Map{
			dao.DriverStatisticsDaily.OrderCount:   model.Increment(dao.DriverStatisticsDaily.OrderCount, 1),
			dao.DriverStatisticsDaily.IncomeAmount: model.Increment(dao.DriverStatisticsDaily.IncomeAmount, incomeAmount),
			dao.DriverStatisticsDaily.Version:      model.Increment(dao.DriverStatisticsDaily.Version, 1),
			dao.DriverStatisticsDaily.UpdatedAt:    dao.DriverStatisticsDaily.UpdatedAt,
		})); err != nil {
			return
		}

		for _, fileID := range []string{in.FrontPhoto, in.BackPhoto, in.LeftPhoto, in.RightPhoto, in.PlatePhoto, in.VinPhoto, in.DashboardPhoto, in.InteriorPhoto, in.TrunkPhoto} {
			if fileID != "" {
				if _, err = model.UpdateOne[po.File](ctx, dao.File, &do.File{
					IsUsed: true,
				}, model.WithUK(gdb.Map{
					dao.File.FileId: fileID,
				})); err != nil {
					return
				}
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
				case constant.OrderStatusUnpaid:
					err = errcode.New(errcode.ErrValidationFailed, "订单费用已确认")
				case constant.OrderStatusPaid:
					err = errcode.New(errcode.ErrValidationFailed, "订单已完成")
				case constant.OrderStatusCancelled:
					err = errcode.New(errcode.ErrValidationFailed, "订单已取消")
				default:
					err = errcode.ErrOperationFailed
				}
			}
		}
		return
	}

	if _, svcErr := service.Notice().UserOrderStatusChanged(ctx, &dto.NoticeUserOrderStatusChangedIn{
		UserID:  orderInfoOut.UserID,
		OrderID: in.OrderID,
		Status:  status,
	}); svcErr != nil {
		g.Log().Error(ctx, svcErr)
	}

	return &dto.OrderConfirmFeeByDriverOut{}, nil
}
