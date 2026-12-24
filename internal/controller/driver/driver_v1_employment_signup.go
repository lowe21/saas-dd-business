package driver

import (
	"context"

	"saas-dd-business/api/driver/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) EmploymentSignup(ctx context.Context, req *v1.EmploymentSignupReq) (res *v1.EmploymentSignupRes, err error) {
	out, err := service.Driver().EmploymentSignup(ctx, &dto.DriverEmploymentSignupIn{
		DriverID:     req.IdentityID,
		EmploymentID: req.EmploymentID,
		Months:       req.Months,
	})
	if err != nil {
		return
	}

	return &v1.EmploymentSignupRes{
		TotalFee: out.TotalFee,
		PayInfo:  out.PayInfo,
	}, nil
}
