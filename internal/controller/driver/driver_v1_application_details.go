package driver

import (
	"context"

	"saas-dd-business/api/driver/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) ApplicationDetails(ctx context.Context, req *v1.ApplicationDetailsReq) (res *v1.ApplicationDetailsRes, err error) {
	driverInfoOut, err := service.Driver().Info(ctx, &dto.DriverInfoIn{
		DriverID: req.IdentityID,
	})
	if err != nil {
		return
	}
	if driverInfoOut.ApplicationID == "" {
		res = &v1.ApplicationDetailsRes{}
		return
	}

	driverApplicationInfoOut, err := service.Driver().ApplicationInfoOrNil(ctx, &dto.DriverApplicationInfoIn{
		ApplicationID: driverInfoOut.ApplicationID,
		DriverID:      req.IdentityID,
	})
	if err != nil {
		return
	}
	if driverApplicationInfoOut == nil {
		res = &v1.ApplicationDetailsRes{}
		return
	}

	driverApplicationLogOut, err := service.Driver().ApplicationLog(ctx, &dto.DriverApplicationLogIn{
		ApplicationID: driverInfoOut.ApplicationID,
	})
	if err != nil {
		return
	}

	logList := make([]*v1.ApplicationLogItem, len(driverApplicationLogOut.List))
	for i, item := range driverApplicationLogOut.List {
		logList[i] = &v1.ApplicationLogItem{
			OperatorID:   item.OperatorID,
			OperatorType: item.OperatorType,
			OperatorName: item.OperatorName,
			Title:        item.Title,
			Content:      item.Content,
			CreatedAt:    item.CreatedAt.String(),
		}
	}

	return &v1.ApplicationDetailsRes{
		Info: &v1.ApplicationInfo{
			ApplicationID:            driverInfoOut.ApplicationID,
			RegionID:                 driverApplicationInfoOut.RegionID,
			Name:                     driverApplicationInfoOut.Name,
			Gender:                   driverApplicationInfoOut.Gender,
			Address:                  driverApplicationInfoOut.Address,
			IDCardNumber:             driverApplicationInfoOut.IDCardNumber,
			IDCardStartDate:          driverApplicationInfoOut.IDCardStartDate.Format("Y-m-d"),
			IDCardEndDate:            driverApplicationInfoOut.IDCardEndDate.Format("Y-m-d"),
			IDCardIsLongterm:         driverApplicationInfoOut.IDCardIsLongterm,
			IDCardPortrait:           driverApplicationInfoOut.IDCardPortrait,
			IDCardNational:           driverApplicationInfoOut.IDCardNational,
			IDCardHandheld:           driverApplicationInfoOut.IDCardHandheld,
			DriverLicenseType:        driverApplicationInfoOut.DriverLicenseType,
			DriverLicenseIssueDate:   driverApplicationInfoOut.DriverLicenseIssueDate.Format("Y-m-d"),
			DriverLicenseExpiryDate:  driverApplicationInfoOut.DriverLicenseExpiryDate.Format("Y-m-d"),
			DriverLicenseIsLongterm:  driverApplicationInfoOut.DriverLicenseIsLongterm,
			DriverLicenseOriginal:    driverApplicationInfoOut.DriverLicenseOriginal,
			DriverLicenseCopy:        driverApplicationInfoOut.DriverLicenseCopy,
			NoCriminalLetter:         driverApplicationInfoOut.NoCriminalLetter,
			UrgentContactPhoneNumber: driverApplicationInfoOut.UrgentContactPhoneNumber,
			UrgentContactName:        driverApplicationInfoOut.UrgentContactName,
			Status:                   driverApplicationInfoOut.Status,
			RejectReason:             driverApplicationInfoOut.RejectReason,
			CreatedAt:                driverApplicationInfoOut.CreatedAt.String(),
		},
		LogList: logList,
	}, nil
}
