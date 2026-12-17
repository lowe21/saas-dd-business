package admin

import (
	"context"

	"saas-dd-business/api/admin/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) DriverApplicationInfo(ctx context.Context, req *v1.DriverApplicationInfoReq) (res *v1.DriverApplicationInfoRes, err error) {
	out, err := service.Driver().ApplicationInfoByAdmin(ctx, &dto.DriverApplicationInfoByAdminIn{
		ApplicationID: req.ApplicationID,
	})
	if err != nil {
		return
	}

	return &v1.DriverApplicationInfoRes{
		RegionName:               out.RegionName,
		Name:                     out.Name,
		Gender:                   out.Gender,
		Address:                  out.Address,
		IDCardNumber:             out.IDCardNumber,
		IDCardStartDate:          out.IDCardStartDate.Format("Y-m-d"),
		IDCardEndDate:            out.IDCardEndDate.Format("Y-m-d"),
		IDCardIsLongterm:         out.IDCardIsLongterm,
		IDCardPortrait:           out.IDCardPortrait,
		IDCardNational:           out.IDCardNational,
		IDCardHandheld:           out.IDCardHandheld,
		DriverLicenseType:        out.DriverLicenseType,
		DriverLicenseIssueDate:   out.DriverLicenseIssueDate.Format("Y-m-d"),
		DriverLicenseExpiryDate:  out.DriverLicenseExpiryDate.Format("Y-m-d"),
		DriverLicenseIsLongterm:  out.DriverLicenseIsLongterm,
		DriverLicenseOriginal:    out.DriverLicenseOriginal,
		DriverLicenseCopy:        out.DriverLicenseCopy,
		NoCriminalLetter:         out.NoCriminalLetter,
		UrgentContactPhoneNumber: out.UrgentContactPhoneNumber,
		UrgentContactName:        out.UrgentContactName,
		Status:                   out.Status,
		RejectReason:             out.RejectReason,
		ReviewerName:             out.ReviewerName,
		ReviewedAt:               out.ReviewedAt.String(),
		CreatedAt:                out.CreatedAt.String(),
	}, nil
}
