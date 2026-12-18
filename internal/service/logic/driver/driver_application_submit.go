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
	"saas-dd-business/util"
)

// ApplicationSubmit 司机提交入驻申请
//
// 参数:
//   - ctx: 上下文
//   - in.DriverID: 司机编号
//   - in.RegionID: 区域编号
//   - in.Name: 名称
//   - in.Gender: 性别；MALE=男，FEMALE=女
//   - in.Address: 住址
//   - in.IDCardNumber: 身份证号码
//   - in.IDCardStartDate: 身份证有效期起始日期
//   - in.IDCardEndDate: 身份证有效期结束日期
//   - in.IDCardIsLongterm: 身份证是否长期
//   - in.IDCardPortrait: 身份证人像面照片
//   - in.IDCardNational: 身份证国徽面照片
//   - in.IDCardHandheld: 身份证手持照片
//   - in.DriverLicenseType: 驾驶证类型
//   - in.DriverLicenseIssueDate: 驾驶证领取日期
//   - in.DriverLicenseExpiryDate: 驾驶证到期日期
//   - in.DriverLicenseIsLongterm: 驾驶证是否长期
//   - in.DriverLicenseOriginal: 驾驶证正本照片
//   - in.DriverLicenseCopy: 驾驶证副本照片
//   - in.NoCriminalLetter: 无犯罪记录证明照片
//   - in.UrgentContactPhoneNumber: 紧急联系人手机号码
//   - in.UrgentContactName: 紧急联系人名称
//
// 返回:
//   - out.ApplicationID: 申请编号
//   - err: 错误
func (d *Driver) ApplicationSubmit(ctx context.Context, in *dto.DriverApplicationSubmitIn) (out *dto.DriverApplicationSubmitOut, err error) {
	regionInfoOut, err := service.Region().Info(ctx, &dto.RegionInfoIn{
		RegionID: in.RegionID,
	})
	if err != nil {
		return
	}
	if !regionInfoOut.Status {
		err = errcode.New(errcode.ErrValidationFailed, "所选区域暂未开通服务")
		return
	}

	driverInfoOut, err := service.Driver().Info(ctx, &dto.DriverInfoIn{
		DriverID: in.DriverID,
	})
	if err != nil {
		return
	}
	if driverInfoOut.Status != constant.DriverStatusUnjoined {
		switch driverInfoOut.Status {
		case constant.DriverStatusNormal:
			err = errcode.New(errcode.ErrValidationFailed, "入驻申请已完成")
			return
		case constant.DriverStatusDisabled:
			err = errcode.New(errcode.ErrValidationFailed, "账号已禁用")
			return
		default:
			err = errcode.New(errcode.ErrValidationFailed, "司机状态无效")
			return
		}
	}
	if driverInfoOut.ApplicationID != "" {
		driverApplicationInfoOut, svcErr := service.Driver().ApplicationInfoOrNil(ctx, &dto.DriverApplicationInfoIn{
			ApplicationID: driverInfoOut.ApplicationID,
		})
		if svcErr != nil {
			err = svcErr
			return
		}
		if driverApplicationInfoOut != nil && driverApplicationInfoOut.Status != constant.DriverApplicationStatusRejected {
			switch driverApplicationInfoOut.Status {
			case constant.DriverApplicationStatusReviewing:
				err = errcode.New(errcode.ErrValidationFailed, "入驻申请审核中，请耐心等待")
				return
			case constant.DriverApplicationStatusApproved:
				err = errcode.New(errcode.ErrValidationFailed, "入驻申请已通过，无需重复提交")
				return
			default:
				err = errcode.New(errcode.ErrValidationFailed, "司机入驻申请状态无效")
				return
			}
		}
	}
	if driverInfoOut.PhoneNumber == in.UrgentContactPhoneNumber {
		err = errcode.New(errcode.ErrValidationFailed, "不能把自己设置为紧急联系人")
		return
	}

	now := gtime.Now()
	applicationID := util.Unique(now)
	idCardEndDate := in.IDCardEndDate
	if in.IDCardIsLongterm {
		idCardEndDate = gtime.New()
	}
	driverLicenseExpiryDate := in.DriverLicenseExpiryDate
	if in.DriverLicenseIsLongterm {
		driverLicenseExpiryDate = gtime.New()
	}

	if err = model.Transaction[po.Driver](ctx, dao.Driver, func(ctx context.Context, _ gdb.TX) (err error) {
		if err = model.UpdateOneOrFail[po.Driver](ctx, dao.Driver, &do.Driver{
			ApplicationId: applicationID,
			Version:       model.Increment(dao.Driver.Version, 1),
		}, model.WithUK(gdb.Map{
			dao.Driver.DriverId: in.DriverID,
		}), model.WithInvalidateUK(gdb.Map{
			dao.Driver.PhoneNumber: driverInfoOut.PhoneNumber,
		}), model.WithCondition(gdb.Map{
			dao.Driver.ApplicationId: driverInfoOut.ApplicationID,
			dao.Driver.Status:        driverInfoOut.Status,
			dao.Driver.Version:       driverInfoOut.Version,
		})); err != nil {
			return
		}

		if _, err = model.Insert[po.DriverApplication](ctx, dao.DriverApplication, &do.DriverApplication{
			ApplicationId:            applicationID,
			DriverId:                 in.DriverID,
			RegionId:                 in.RegionID,
			Name:                     in.Name,
			Gender:                   in.Gender,
			Address:                  in.Address,
			IdCardNumber:             in.IDCardNumber,
			IdCardStartDate:          in.IDCardStartDate,
			IdCardEndDate:            idCardEndDate,
			IdCardIsLongterm:         in.IDCardIsLongterm,
			IdCardPortrait:           in.IDCardPortrait,
			IdCardNational:           in.IDCardNational,
			IdCardHandheld:           in.IDCardHandheld,
			DriverLicenseType:        in.DriverLicenseType,
			DriverLicenseIssueDate:   in.DriverLicenseIssueDate,
			DriverLicenseExpiryDate:  driverLicenseExpiryDate,
			DriverLicenseIsLongterm:  in.DriverLicenseIsLongterm,
			DriverLicenseOriginal:    in.DriverLicenseOriginal,
			DriverLicenseCopy:        in.DriverLicenseCopy,
			NoCriminalLetter:         in.NoCriminalLetter,
			UrgentContactPhoneNumber: in.UrgentContactPhoneNumber,
			UrgentContactName:        in.UrgentContactName,
			Status:                   constant.DriverApplicationStatusReviewing,
			CreatedAt:                now,
		}, model.WithInvalidateUK(gdb.Map{
			dao.DriverApplication.ApplicationId: applicationID,
		})); err != nil {
			return
		}

		if _, err = model.Insert[po.DriverApplicationLog](ctx, dao.DriverApplicationLog, &do.DriverApplicationLog{
			ApplicationId: applicationID,
			OperatorId:    in.DriverID,
			OperatorType:  constant.IdentityTypeDriver,
			OperatorName:  in.Name,
			Title:         "入驻申请已提交",
			Content:       "申请已进入系统审核列表，请耐心等待",
			CreatedAt:     now,
		}); err != nil {
			return
		}

		for _, fileID := range []string{in.IDCardPortrait, in.IDCardNational, in.IDCardHandheld, in.DriverLicenseOriginal, in.DriverLicenseCopy, in.NoCriminalLetter} {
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
			err = errcode.New(err, "提交入驻申请失败")
		}
		return
	}

	return &dto.DriverApplicationSubmitOut{
		ApplicationID: applicationID,
	}, nil
}
