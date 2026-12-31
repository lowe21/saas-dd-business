package driver

import (
	"context"

	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// ApplicationDetails 司机入驻申请详情
//
// 参数:
//   - ctx: 上下文
//   - in.DriverID: 司机编号
//
// 返回:
//   - out.Info: 申请信息
//   - out.LogList: 日志列表
//   - err: 错误
func (d *Driver) ApplicationDetails(ctx context.Context, in *dto.DriverApplicationDetailsIn) (out *dto.DriverApplicationDetailsOut, err error) {
	defer func() {
		if err == nil && out == nil {
			out = &dto.DriverApplicationDetailsOut{}
		}
	}()

	driverInfoOut, err := service.Driver().Info(ctx, &dto.DriverInfoIn{
		DriverID: in.DriverID,
	})
	if err != nil || driverInfoOut.ApplicationID == "" {
		return
	}

	driverApplicationInfoOut, err := service.Driver().ApplicationInfoOrNil(ctx, &dto.DriverApplicationInfoIn{
		ApplicationID: driverInfoOut.ApplicationID,
	})
	if err != nil || driverApplicationInfoOut == nil {
		return
	}

	driverApplicationLogListOut, err := service.Driver().ApplicationLogList(ctx, &dto.DriverApplicationLogListIn{
		ApplicationID: driverInfoOut.ApplicationID,
	})
	if err != nil {
		return
	}

	return &dto.DriverApplicationDetailsOut{
		Info: &dto.DriverApplicationInfo{
			ApplicationID:            driverInfoOut.ApplicationID,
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
			CreatedAt:                driverApplicationInfoOut.CreatedAt,
		},
		LogList: driverApplicationLogListOut.List,
	}, nil
}
