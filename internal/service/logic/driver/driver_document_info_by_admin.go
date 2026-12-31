package driver

import (
	"context"

	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// DocumentInfoByAdmin 司机证件信息
//
// 参数:
//   - ctx: 上下文
//   - in.DriverID: 司机编号
//
// 返回:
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
//   - err: 错误
func (d *Driver) DocumentInfoByAdmin(ctx context.Context, in *dto.DriverDocumentInfoByAdminIn) (out *dto.DriverDocumentInfoByAdminOut, err error) {
	driverDocumentInfoOut, err := service.Driver().DocumentInfo(ctx, &dto.DriverDocumentInfoIn{
		DriverID: in.DriverID,
	})
	if err != nil {
		return
	}

	return &dto.DriverDocumentInfoByAdminOut{
		IDCardNumber:            driverDocumentInfoOut.IDCardNumber,
		IDCardStartDate:         driverDocumentInfoOut.IDCardStartDate,
		IDCardEndDate:           driverDocumentInfoOut.IDCardEndDate,
		IDCardIsLongterm:        driverDocumentInfoOut.IDCardIsLongterm,
		IDCardPortrait:          driverDocumentInfoOut.IDCardPortrait,
		IDCardNational:          driverDocumentInfoOut.IDCardNational,
		IDCardHandheld:          driverDocumentInfoOut.IDCardHandheld,
		DriverLicenseType:       driverDocumentInfoOut.DriverLicenseType,
		DriverLicenseIssueDate:  driverDocumentInfoOut.DriverLicenseIssueDate,
		DriverLicenseExpiryDate: driverDocumentInfoOut.DriverLicenseExpiryDate,
		DriverLicenseIsLongterm: driverDocumentInfoOut.DriverLicenseIsLongterm,
		DriverLicenseOriginal:   driverDocumentInfoOut.DriverLicenseOriginal,
		DriverLicenseCopy:       driverDocumentInfoOut.DriverLicenseCopy,
		NoCriminalLetter:        driverDocumentInfoOut.NoCriminalLetter,
	}, nil
}
