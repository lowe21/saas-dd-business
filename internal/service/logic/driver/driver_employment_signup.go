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
	driverEmploymentInfoOut, err := service.Driver().EmploymentInfoOrNil(ctx, &dto.DriverEmploymentInfoIn{
		EmploymentID: in.EmploymentID,
	})
	if err != nil {
		return
	}
	if driverEmploymentInfoOut == nil {
		err = errcode.New(errcode.ErrValidationFailed, "用工类型不存在")
		return
	}
	if !driverEmploymentInfoOut.Status {
		err = errcode.New(errcode.ErrValidationFailed, "用工类型已禁用")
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

	driverEmploymentSignupInfoOut, err := service.Driver().EmploymentSignupInfo(ctx, &dto.DriverEmploymentSignupInfoIn{
		DriverID: in.DriverID,
		RegionID: driverEmploymentInfoOut.RegionID,
	})
	if err != nil {
		return
	}
	if driverEmploymentSignupInfoOut.Status == constant.DriverEmploymentSignupStatusSigned && driverEmploymentSignupInfoOut.EmploymentType != driverEmploymentInfoOut.EmploymentType {
		err = errcode.New(errcode.ErrValidationFailed, "签约未到期，不能变更用工类型")
		return
	}

	totalFee := util.DecimalMul(driverEmploymentInfoOut.MonthlyFee, float64(in.Months))
	if totalFee > 0 {
		err = errcode.New(errcode.ErrValidationFailed, "暂未实现")
		return
	}

	now := gtime.Now()

	if err = model.Transaction[po.DriverEmploymentSignup](ctx, dao.DriverEmploymentSignup, func(ctx context.Context, _ gdb.TX) (err error) {
		expiredAt := now
		if driverEmploymentSignupInfoOut.ExpiredAt.After(expiredAt) {
			expiredAt = driverEmploymentSignupInfoOut.ExpiredAt
		}
		expiredAt = expiredAt.AddDate(0, in.Months, 0)

		if driverEmploymentSignupInfoOut.Status == constant.DriverEmploymentSignupStatusUnsigned {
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
		} else {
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
				dao.DriverEmploymentSignup.Version: driverEmploymentSignupInfoOut.Version,
			})); err != nil {
				return
			}
		}

		employmentType := ""
		if driverEmploymentInfoOut.EmploymentType == constant.DriverEmploymentTypeFullTime {
			employmentType = "全职"
		}
		if driverEmploymentInfoOut.EmploymentType == constant.DriverEmploymentTypePartTime {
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
	}); err != nil {
		if errcode.Is(err, errcode.ErrOperationFailed) {
			err = errcode.New(err, "用工签约失败")
		}
		return
	}

	return &dto.DriverEmploymentSignupOut{
		TotalFee: totalFee,
	}, nil
}
