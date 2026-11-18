package driver

import (
	"context"

	"saas-dd-business/api/driver/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) ApplicationInfo(ctx context.Context, req *v1.ApplicationInfoReq) (res *v1.ApplicationInfoRes, err error) {
	driverInfoOut, err := service.Driver().Info(ctx, &dto.DriverInfoIn{
		DriverID: req.IdentityID,
	})
	if err != nil {
		return
	}
	if driverInfoOut.ApplicationID == "" {
		res = &v1.ApplicationInfoRes{}
		return
	}

	driverApplicationInfoOut, err := service.Driver().ApplicationInfoOrNil(ctx, &dto.DriverApplicationInfoIn{
		ApplicationID: driverInfoOut.ApplicationID,
	})
	if err != nil {
		return
	}
	if driverApplicationInfoOut == nil || driverApplicationInfoOut.DriverID != req.IdentityID {
		res = &v1.ApplicationInfoRes{}
		return
	}

	return &v1.ApplicationInfoRes{
		ApplicationID:            driverInfoOut.ApplicationID,
		RegionID:                 driverApplicationInfoOut.RegionID,
		Name:                     driverApplicationInfoOut.Name,
		Gender:                   driverApplicationInfoOut.Gender,
		Address:                  driverApplicationInfoOut.Address,
		IDCardNumber:             driverApplicationInfoOut.IDCardNumber,
		IDCardStartDate:          driverApplicationInfoOut.IDCardStartDate.String(),
		IDCardEndDate:            driverApplicationInfoOut.IDCardEndDate.String(),
		IDCardIsLongterm:         driverApplicationInfoOut.IDCardIsLongterm,
		IDCardPortrait:           driverApplicationInfoOut.IDCardPortrait,
		IDCardNational:           driverApplicationInfoOut.IDCardNational,
		IDCardHandheld:           driverApplicationInfoOut.IDCardHandheld,
		DriverLicenseType:        driverApplicationInfoOut.DriverLicenseType,
		DriverLicenseIssueDate:   driverApplicationInfoOut.DriverLicenseIssueDate.String(),
		DriverLicenseExpiryDate:  driverApplicationInfoOut.DriverLicenseExpiryDate.String(),
		DriverLicenseIsLongterm:  driverApplicationInfoOut.DriverLicenseIsLongterm,
		DriverLicenseOriginal:    driverApplicationInfoOut.DriverLicenseOriginal,
		DriverLicenseCopy:        driverApplicationInfoOut.DriverLicenseCopy,
		NoCriminalLetter:         driverApplicationInfoOut.NoCriminalLetter,
		UrgentContactPhoneNumber: driverApplicationInfoOut.UrgentContactPhoneNumber,
		UrgentContactName:        driverApplicationInfoOut.UrgentContactName,
		Status:                   driverApplicationInfoOut.Status,
		RejectReason:             driverApplicationInfoOut.RejectReason,
		CreatedAt:                driverApplicationInfoOut.CreatedAt.String(),
	}, nil
}
