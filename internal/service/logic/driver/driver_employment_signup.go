package driver

import (
	"context"
	"fmt"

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
	"saas-dd-business/util"
)

// EmploymentSignup 司机用工签约
//
// 参数:
//   - in.DriverID: 司机编号
//   - in.EmploymentID: 用工编号
//   - in.Months: 月数
//
// 返回:
//   - out.TotalFee: 总费用；单位：元
//   - out.PayInfo: 支付信息
//   - err: 错误
func (d *Driver) EmploymentSignup(ctx context.Context, in *dto.DriverEmploymentSignupIn) (out *dto.DriverEmploymentSignupOut, err error) {
	driverEmploymentInfoOut, err := service.Driver().EmploymentInfo(ctx, &dto.DriverEmploymentInfoIn{
		EmploymentID: in.EmploymentID,
	})
	if err != nil {
		return
	}

	driverRegionInfoOut, err := service.Driver().RegionInfoOrNil(ctx, &dto.DriverRegionInfoIn{
		DriverID: in.DriverID,
		RegionID: driverEmploymentInfoOut.RegionID,
	})
	if err != nil {
		return
	}
	if driverRegionInfoOut == nil {
		err = errcode.New(errcode.ErrValidationFailed, "未入驻该区域")
		return
	}

	now := gtime.Now()

	entity, err := model.FindOne[po.DriverEmploymentSignup](ctx, dao.DriverEmploymentSignup, model.WithUK(gdb.Map{
		dao.DriverEmploymentSignup.DriverId: in.DriverID,
		dao.DriverEmploymentSignup.RegionId: driverEmploymentInfoOut.RegionID,
	}))
	if err != nil {
		return
	}
	if entity != nil && entity.ExpiredAt.After(now) && entity.EmploymentType != driverEmploymentInfoOut.EmploymentType {
		err = errcode.New(errcode.ErrValidationFailed, "签约未到期，不能更换用工类型")
		return
	}

	totalFee := util.DecimalMul(driverEmploymentInfoOut.MonthlyFee, float64(in.Months))
	if totalFee > 0 {
		err = errcode.New(errcode.ErrValidationFailed, "暂未实现")
		return
	}

	if err = model.Transaction[po.DriverEmploymentSignup](ctx, dao.DriverEmploymentSignup, func(ctx context.Context, _ gdb.TX) (err error) {
		expiredAt := now
		if entity != nil && entity.ExpiredAt.After(now) {
			expiredAt = entity.ExpiredAt
		}
		expiredAt = expiredAt.AddDate(0, in.Months, 0)

		if entity != nil {
			if err = model.UpdateOneOrFail[po.DriverEmploymentSignup](ctx, dao.DriverEmploymentSignup, &do.DriverEmploymentSignup{
				EmploymentId:    in.EmploymentID,
				EmploymentType:  driverEmploymentInfoOut.EmploymentType,
				MonthlyFee:      driverEmploymentInfoOut.MonthlyFee,
				CommissionRatio: driverEmploymentInfoOut.CommissionRatio,
				CommissionFee:   driverEmploymentInfoOut.CommissionFee,
				ExpiredAt:       expiredAt,
				Version:         model.Increment(dao.DriverEmploymentSignup.Version, 1),
			}, model.WithUK(gdb.Map{
				dao.DriverEmploymentSignup.DriverId: in.DriverID,
				dao.DriverEmploymentSignup.RegionId: driverEmploymentInfoOut.RegionID,
			}), model.WithCondition(gdb.Map{
				dao.DriverEmploymentSignup.Version: entity.Version,
			})); err != nil {
				return
			}
		} else {
			if _, err = model.Insert[po.DriverEmploymentSignup](ctx, dao.DriverEmploymentSignup, &do.DriverEmploymentSignup{
				DriverId:        in.DriverID,
				RegionId:        driverEmploymentInfoOut.RegionID,
				EmploymentId:    in.EmploymentID,
				EmploymentType:  driverEmploymentInfoOut.EmploymentType,
				MonthlyFee:      driverEmploymentInfoOut.MonthlyFee,
				CommissionRatio: driverEmploymentInfoOut.CommissionRatio,
				CommissionFee:   driverEmploymentInfoOut.CommissionFee,
				ExpiredAt:       expiredAt,
			}, model.WithInvalidateUK(gdb.Map{
				dao.DriverEmploymentSignup.DriverId: in.DriverID,
				dao.DriverEmploymentSignup.RegionId: driverEmploymentInfoOut.RegionID,
			})); err != nil {
				return
			}
		}

		employmentType := ""
		switch driverEmploymentInfoOut.EmploymentType {
		case constant.DriverEmploymentTypeFullTime:
			employmentType = "全职"
		case constant.DriverEmploymentTypePartTime:
			employmentType = "兼职"
		}

		_, err = model.Insert[po.DriverEmploymentSignupLog](ctx, dao.DriverEmploymentSignupLog, &do.DriverEmploymentSignupLog{
			DriverId:     in.DriverID,
			RegionId:     driverEmploymentInfoOut.RegionID,
			OperatorId:   in.DriverID,
			OperatorType: constant.IdentityTypeDriver,
			Content:      fmt.Sprintf("%s签约%d个月，总费用：%.2f，到期时间：%s", employmentType, in.Months, totalFee, expiredAt.String()),
		})
		return
	}, model.WithTXRetries(1)); err != nil {
		return
	}

	return &dto.DriverEmploymentSignupOut{
		TotalFee: totalFee,
	}, nil
}
