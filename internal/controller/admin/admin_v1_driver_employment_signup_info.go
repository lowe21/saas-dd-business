package admin

import (
	"context"

	"saas-dd-business/api/admin/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) DriverEmploymentSignupInfo(ctx context.Context, req *v1.DriverEmploymentSignupInfoReq) (res *v1.DriverEmploymentSignupInfoRes, err error) {
	out, err := service.Driver().EmploymentSignupInfo(ctx, &dto.DriverEmploymentSignupInfoIn{
		DriverID: req.DriverID,
		RegionID: req.RegionID,
	})
	if err != nil {
		return
	}

	return &v1.DriverEmploymentSignupInfoRes{
		EmploymentID:    out.EmploymentID,
		EmploymentType:  out.EmploymentType,
		MonthlyFee:      out.MonthlyFee,
		CommissionRatio: out.CommissionRatio,
		CommissionFee:   out.CommissionFee,
		ExpiredAt:       out.ExpiredAt.String(),
		Status:          out.Status,
	}, nil
}
