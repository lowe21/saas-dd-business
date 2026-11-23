package driver

import (
	"context"

	"github.com/lowe21/lxv/pkg/errcode"

	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// ApplicationInfoByUser 司机申请入驻信息
//
// 参数:
//   - ctx: 上下文
//   - in.DriverID: 司机编号
//   - in.ApplicationID: 申请编号
//
// 返回:
//   - out.RegionID: 区域编号
//   - out.Name: 名称
//   - out.Gender: 性别；MALE=男，FEMALE=女
//   - out.Address: 住址
//   - out.IDCardNumber: 身份证号码
//   - out.IDCardStartDate: 身份证有效期起始日期
//   - out.IDCardEndDate: 身份证有效期结束日期
//   - out.IDCardIsLongterm: 身份证是否长期
//   - out.IDCardPortrait: 身份证人像面照片
//   - out.IDCardNational: 身份证国徽面照片
//   - out.IDCardHandheld: 身份证手持照片
//   - out.DriverLicenseType: 驾驶证类型
//   - out.DriverLicenseIssueDate: 驾驶证领取日期
//   - out.DriverLicenseExpiryDate: 驾驶证到期日期
//   - out.DriverLicenseIsLongterm: 驾驶证是否长期
//   - out.DriverLicenseOriginal: 驾驶证正本照片
//   - out.DriverLicenseCopy: 驾驶证副本照片
//   - out.NoCriminalLetter: 无犯罪记录证明照片
//   - out.UrgentContactPhoneNumber: 紧急联系人手机号码
//   - out.UrgentContactName: 紧急联系人名称
//   - out.Status: 状态；REVIEWING=审核中，APPROVED=已通过，REJECTED=已驳回
//   - out.RejectReason: 驳回原因
//   - out.ReviewerID: 审核人编号
//   - out.ReviewerName: 审核人名称
//   - out.ReviewedAt: 审核时间
//   - out.CreatedAt: 创建时间
//   - out.Version: 乐观锁版本号
//   - err: 错误
func (d *Driver) ApplicationInfoByUser(ctx context.Context, in *dto.DriverApplicationInfoByDriverIn) (out *dto.DriverApplicationInfoByDriverOut, err error) {
	driverApplicationInfoOut, err := service.Driver().ApplicationInfo(ctx, &dto.DriverApplicationInfoIn{
		ApplicationID: in.ApplicationID,
	})
	if err != nil {
		return
	}
	if driverApplicationInfoOut.DriverID != in.DriverID {
		err = errcode.New(errcode.ErrValidationFailed, "司机入驻申请不存在")
		return
	}

	return &dto.DriverApplicationInfoByDriverOut{
		RegionID:                 driverApplicationInfoOut.RegionID,
		Name:                     driverApplicationInfoOut.Name,
		Gender:                   driverApplicationInfoOut.Gender,
		Address:                  driverApplicationInfoOut.Address,
		IDCardNumber:             driverApplicationInfoOut.IDCardNumber,
		IDCardStartDate:          driverApplicationInfoOut.IDCardStartDate,
		IDCardEndDate:            driverApplicationInfoOut.IDCardEndDate,
		IDCardIsLongterm:         driverApplicationInfoOut.IDCardIsLongterm,
		IDCardPortrait:           driverApplicationInfoOut.IDCardPortrait,
		IDCardNational:           driverApplicationInfoOut.IDCardNational,
		IDCardHandheld:           driverApplicationInfoOut.IDCardHandheld,
		DriverLicenseType:        driverApplicationInfoOut.DriverLicenseType,
		DriverLicenseIssueDate:   driverApplicationInfoOut.DriverLicenseIssueDate,
		DriverLicenseExpiryDate:  driverApplicationInfoOut.DriverLicenseExpiryDate,
		DriverLicenseIsLongterm:  driverApplicationInfoOut.DriverLicenseIsLongterm,
		DriverLicenseOriginal:    driverApplicationInfoOut.DriverLicenseOriginal,
		DriverLicenseCopy:        driverApplicationInfoOut.DriverLicenseCopy,
		NoCriminalLetter:         driverApplicationInfoOut.NoCriminalLetter,
		UrgentContactPhoneNumber: driverApplicationInfoOut.UrgentContactPhoneNumber,
		UrgentContactName:        driverApplicationInfoOut.UrgentContactName,
		Status:                   driverApplicationInfoOut.Status,
		RejectReason:             driverApplicationInfoOut.RejectReason,
		ReviewerID:               driverApplicationInfoOut.ReviewerID,
		ReviewerName:             driverApplicationInfoOut.ReviewerName,
		ReviewedAt:               driverApplicationInfoOut.ReviewedAt,
		CreatedAt:                driverApplicationInfoOut.CreatedAt,
		Version:                  driverApplicationInfoOut.Version,
	}, nil
}
