package driver

import (
	"context"

	"github.com/gogf/gf/v2/os/gtime"

	"saas-dd-business/api/driver/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) ApplicationSubmit(ctx context.Context, req *v1.ApplicationSubmitReq) (res *v1.ApplicationSubmitRes, err error) {
	driverApplicationSubmitOut, err := service.Driver().ApplicationSubmit(ctx, &dto.DriverApplicationSubmitIn{
		DriverID:                 req.IdentityID,
		RegionID:                 req.RegionID,
		Name:                     req.Name,
		Gender:                   req.Gender,
		Address:                  req.Address,
		IDCardNumber:             req.IDCardNumber,
		IDCardStartDate:          gtime.NewFromStr(req.IDCardStartDate),
		IDCardEndDate:            gtime.NewFromStr(req.IDCardEndDate),
		IDCardIsLongterm:         req.IDCardIsLongterm,
		IDCardPortrait:           req.IDCardPortrait,
		IDCardNational:           req.IDCardNational,
		IDCardHandheld:           req.IDCardHandheld,
		DriverLicenseType:        req.DriverLicenseType,
		DriverLicenseIssueDate:   gtime.NewFromStr(req.DriverLicenseIssueDate),
		DriverLicenseExpiryDate:  gtime.NewFromStr(req.DriverLicenseExpiryDate),
		DriverLicenseIsLongterm:  req.DriverLicenseIsLongterm,
		DriverLicenseOriginal:    req.DriverLicenseOriginal,
		DriverLicenseCopy:        req.DriverLicenseCopy,
		NoCriminalLetter:         req.NoCriminalLetter,
		UrgentContactPhoneNumber: req.UrgentContactPhoneNumber,
		UrgentContactName:        req.UrgentContactName,
	})
	if err != nil {
		return
	}

	return &v1.ApplicationSubmitRes{
		ApplicationID: driverApplicationSubmitOut.ApplicationID,
	}, nil
}
