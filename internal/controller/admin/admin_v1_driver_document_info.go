package admin

import (
	"context"

	"saas-dd-business/api/admin/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) DriverDocumentInfo(ctx context.Context, req *v1.DriverDocumentInfoReq) (res *v1.DriverDocumentInfoRes, err error) {
	out, err := service.Driver().DocumentInfoByAdmin(ctx, &dto.DriverDocumentInfoByAdminIn{
		DriverID: req.DriverID,
	})
	if err != nil {
		return
	}

	return &v1.DriverDocumentInfoRes{
		IDCardNumber:            out.IDCardNumber,
		IDCardStartDate:         out.IDCardStartDate.Format("Y-m-d"),
		IDCardEndDate:           out.IDCardEndDate.Format("Y-m-d"),
		IDCardIsLongterm:        out.IDCardIsLongterm,
		IDCardPortrait:          out.IDCardPortrait,
		IDCardNational:          out.IDCardNational,
		IDCardHandheld:          out.IDCardHandheld,
		DriverLicenseType:       out.DriverLicenseType,
		DriverLicenseIssueDate:  out.DriverLicenseIssueDate.Format("Y-m-d"),
		DriverLicenseExpiryDate: out.DriverLicenseExpiryDate.Format("Y-m-d"),
		DriverLicenseIsLongterm: out.DriverLicenseIsLongterm,
		DriverLicenseOriginal:   out.DriverLicenseOriginal,
		DriverLicenseCopy:       out.DriverLicenseCopy,
		NoCriminalLetter:        out.NoCriminalLetter,
	}, nil
}
