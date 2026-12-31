package driver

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

// ApplicationReviewByAdmin 司机入驻申请审核
//
// 参数:
//   - ctx: 上下文
//   - in.AdminID: 管理员编号
//   - in.ApplicationID: 申请编号
//   - in.Status: 状态；APPROVED=已通过，REJECTED=已驳回
//   - in.RejectReason: 驳回原因
//
// 返回:
//   - out: 无
//   - err: 错误
func (d *Driver) ApplicationReviewByAdmin(ctx context.Context, in *dto.DriverApplicationReviewByAdminIn) (out *dto.DriverApplicationReviewByAdminOut, err error) {
	driverApplicationInfoOut, err := service.Driver().ApplicationInfo(ctx, &dto.DriverApplicationInfoIn{
		ApplicationID: in.ApplicationID,
	})
	if err != nil {
		return
	}
	if driverApplicationInfoOut.Status != constant.DriverApplicationStatusReviewing {
		switch driverApplicationInfoOut.Status {
		case constant.DriverApplicationStatusApproved:
			err = errcode.New(errcode.ErrValidationFailed, "司机入驻申请已通过")
		case constant.DriverApplicationStatusRejected:
			err = errcode.New(errcode.ErrValidationFailed, "司机入驻申请已驳回")
		default:
			err = errcode.New(errcode.ErrValidationFailed, "司机入驻申请状态无效")
		}
		return
	}

	driverInfoOut, err := service.Driver().Info(ctx, &dto.DriverInfoIn{
		DriverID: driverApplicationInfoOut.DriverID,
	})
	if err != nil {
		return
	}

	adminInfoOut, err := service.Admin().Info(ctx, &dto.AdminInfoIn{
		AdminID: in.AdminID,
	})
	if err != nil {
		return
	}

	if err = model.Transaction[po.DriverApplication](ctx, dao.DriverApplication, func(ctx context.Context, _ gdb.TX) (err error) {
		now := gtime.Now()

		if in.Status == constant.DriverApplicationStatusApproved {
			if err = model.UpdateOneOrFail[po.Driver](ctx, dao.Driver, &do.Driver{
				Name:    driverApplicationInfoOut.Name,
				Gender:  driverApplicationInfoOut.Gender,
				Address: driverApplicationInfoOut.Address,
				Status:  constant.DriverStatusNormal,
				Version: model.Increment(dao.Driver.Version, 1),
			}, model.WithUK(gdb.Map{
				dao.Driver.DriverId: driverApplicationInfoOut.DriverID,
			}), model.WithInvalidateUK(gdb.Map{
				dao.Driver.PhoneNumber: driverInfoOut.PhoneNumber,
			}), model.WithCondition(gdb.Map{
				dao.Driver.Status:  constant.DriverStatusUnjoined,
				dao.Driver.Version: driverInfoOut.Version,
			})); err != nil {
				return
			}
		}

		rejectReason := ""
		content := "恭喜，您入驻申请审核已通过"
		if in.Status == constant.DriverApplicationStatusRejected {
			rejectReason = in.RejectReason
			content = "抱歉，您入驻申请审核已驳回，原因：" + rejectReason
		}

		if err = model.UpdateOneOrFail[po.DriverApplication](ctx, dao.DriverApplication, &do.DriverApplication{
			Status:       in.Status,
			RejectReason: rejectReason,
			ReviewerId:   in.AdminID,
			ReviewerName: adminInfoOut.Name,
			ReviewedAt:   now,
			Version:      model.Increment(dao.DriverApplication.Version, 1),
		}, model.WithUK(gdb.Map{
			dao.DriverApplication.ApplicationId: in.ApplicationID,
		}), model.WithCondition(gdb.Map{
			dao.DriverApplication.Status:  driverApplicationInfoOut.Status,
			dao.DriverApplication.Version: driverApplicationInfoOut.Version,
		})); err != nil {
			return
		}

		if _, err = model.Insert[po.DriverApplicationLog](ctx, dao.DriverApplicationLog, &do.DriverApplicationLog{
			ApplicationId: in.ApplicationID,
			OperatorId:    in.AdminID,
			OperatorType:  constant.IdentityTypeAdmin,
			OperatorName:  adminInfoOut.Name,
			Title:         "入驻申请审核",
			Content:       content,
		}); err != nil {
			return
		}

		if in.Status == constant.DriverApplicationStatusApproved {
			if _, err = model.Insert[po.DriverDocument](ctx, dao.DriverDocument, &do.DriverDocument{
				DriverId:                driverApplicationInfoOut.DriverID,
				IdCardNumber:            driverApplicationInfoOut.IDCardNumber,
				IdCardStartDate:         driverApplicationInfoOut.IDCardStartDate,
				IdCardEndDate:           driverApplicationInfoOut.IDCardEndDate,
				IdCardIsLongterm:        driverApplicationInfoOut.IDCardIsLongterm,
				IdCardPortrait:          driverApplicationInfoOut.IDCardPortrait,
				IdCardNational:          driverApplicationInfoOut.IDCardNational,
				IdCardHandheld:          driverApplicationInfoOut.IDCardHandheld,
				DriverLicenseType:       driverApplicationInfoOut.DriverLicenseType,
				DriverLicenseIssueDate:  driverApplicationInfoOut.DriverLicenseIssueDate,
				DriverLicenseExpiryDate: driverApplicationInfoOut.DriverLicenseExpiryDate,
				DriverLicenseIsLongterm: driverApplicationInfoOut.DriverLicenseIsLongterm,
				DriverLicenseOriginal:   driverApplicationInfoOut.DriverLicenseOriginal,
				DriverLicenseCopy:       driverApplicationInfoOut.DriverLicenseCopy,
				NoCriminalLetter:        driverApplicationInfoOut.NoCriminalLetter,
				CreatedAt:               now,
			}, model.WithInvalidateUK(gdb.Map{
				dao.DriverDocument.DriverId: driverApplicationInfoOut.DriverID,
			})); err != nil {
				return
			}

			if _, err = model.Insert[po.DriverRegion](ctx, dao.DriverRegion, &do.DriverRegion{
				DriverId:  driverApplicationInfoOut.DriverID,
				RegionId:  driverApplicationInfoOut.RegionID,
				CreatedAt: now,
			}, model.WithInvalidateUK(gdb.Map{
				dao.DriverRegion.DriverId: driverApplicationInfoOut.DriverID,
				dao.DriverRegion.RegionId: driverApplicationInfoOut.RegionID,
			})); err != nil {
				return
			}

			_, err = model.Insert[po.DriverUrgentContact](ctx, dao.DriverUrgentContact, &do.DriverUrgentContact{
				DriverId:    driverApplicationInfoOut.DriverID,
				PhoneNumber: driverApplicationInfoOut.UrgentContactPhoneNumber,
				Name:        driverApplicationInfoOut.UrgentContactName,
				CreatedAt:   now,
			}, model.WithInvalidateUK(gdb.Map{
				dao.DriverUrgentContact.DriverId:    driverApplicationInfoOut.DriverID,
				dao.DriverUrgentContact.PhoneNumber: driverApplicationInfoOut.UrgentContactPhoneNumber,
			}))
		}
		return
	}); err != nil {
		if errcode.Is(err, errcode.ErrOperationFailed) {
			driverApplicationInfoOut, err = service.Driver().ApplicationInfo(ctx, &dto.DriverApplicationInfoIn{
				ApplicationID: in.ApplicationID,
			})
			if err == nil {
				switch driverApplicationInfoOut.Status {
				case constant.DriverApplicationStatusApproved:
					err = errcode.New(errcode.ErrValidationFailed, "司机入驻申请已通过")
				case constant.DriverApplicationStatusRejected:
					err = errcode.New(errcode.ErrValidationFailed, "司机入驻申请已驳回")
				default:
					err = errcode.ErrOperationFailed
				}
			}
		}
		return
	}

	return &dto.DriverApplicationReviewByAdminOut{}, nil
}
