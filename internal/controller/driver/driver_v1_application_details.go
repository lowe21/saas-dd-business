package driver

import (
	"context"

	"saas-dd-business/api/driver/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) ApplicationDetails(ctx context.Context, req *v1.ApplicationDetailsReq) (res *v1.ApplicationDetailsRes, err error) {
	out, err := service.Driver().ApplicationDetails(ctx, &dto.DriverApplicationDetailsIn{
		DriverID: req.IdentityID,
	})
	if err != nil {
		return
	}

	info := (*v1.ApplicationInfo)(nil)
	if out.Info != nil {
		info = &v1.ApplicationInfo{
			ApplicationID:            out.Info.ApplicationID,
			RegionID:                 out.Info.RegionID,
			Name:                     out.Info.Name,
			Gender:                   out.Info.Gender,
			Address:                  out.Info.Address,
			IDCardNumber:             out.Info.IDCardNumber,
			IDCardStartDate:          out.Info.IDCardStartDate.Format("Y-m-d"),
			IDCardEndDate:            out.Info.IDCardEndDate.Format("Y-m-d"),
			IDCardIsLongterm:         out.Info.IDCardIsLongterm,
			IDCardPortrait:           out.Info.IDCardPortrait,
			IDCardNational:           out.Info.IDCardNational,
			IDCardHandheld:           out.Info.IDCardHandheld,
			DriverLicenseType:        out.Info.DriverLicenseType,
			DriverLicenseIssueDate:   out.Info.DriverLicenseIssueDate.Format("Y-m-d"),
			DriverLicenseExpiryDate:  out.Info.DriverLicenseExpiryDate.Format("Y-m-d"),
			DriverLicenseIsLongterm:  out.Info.DriverLicenseIsLongterm,
			DriverLicenseOriginal:    out.Info.DriverLicenseOriginal,
			DriverLicenseCopy:        out.Info.DriverLicenseCopy,
			NoCriminalLetter:         out.Info.NoCriminalLetter,
			UrgentContactPhoneNumber: out.Info.UrgentContactPhoneNumber,
			UrgentContactName:        out.Info.UrgentContactName,
			Status:                   out.Info.Status,
			RejectReason:             out.Info.RejectReason,
			CreatedAt:                out.Info.CreatedAt.String(),
		}
	}

	logList := make([]*v1.ApplicationLogItem, len(out.LogList))
	for i, logItem := range out.LogList {
		logList[i] = &v1.ApplicationLogItem{
			OperatorID:   logItem.OperatorID,
			OperatorType: logItem.OperatorType,
			OperatorName: logItem.OperatorName,
			Title:        logItem.Title,
			Content:      logItem.Content,
			CreatedAt:    logItem.CreatedAt.String(),
		}
	}

	return &v1.ApplicationDetailsRes{
		Info:    info,
		LogList: logList,
	}, nil
}
