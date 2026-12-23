package driver

import (
	"context"

	"github.com/gogf/gf/v2/os/gtime"

	"saas-dd-business/api/driver/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) EmploymentSignupInfo(ctx context.Context, req *v1.EmploymentSignupInfoReq) (res *v1.EmploymentSignupInfoRes, err error) {
	out, err := service.Driver().EmploymentSignupInfo(ctx, &dto.DriverEmploymentSignupInfoIn{
		DriverID: req.IdentityID,
		RegionID: req.RegionID,
	})
	if err != nil {
		return
	}

	return &v1.EmploymentSignupInfoRes{
		EmploymentType:  out.EmploymentType,
		CommissionRatio: out.CommissionRatio,
		CommissionFee:   out.CommissionFee,
		ExpiredAt:       out.ExpiredAt.String(),
		Status:          out.ExpiredAt.After(gtime.Now()),
	}, nil
}
