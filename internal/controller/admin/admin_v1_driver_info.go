package admin

import (
	"context"

	"saas-dd-business/api/admin/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) DriverInfo(ctx context.Context, req *v1.DriverInfoReq) (res *v1.DriverInfoRes, err error) {
	out, err := service.Driver().Info(ctx, &dto.DriverInfoIn{
		DriverID: req.DriverID,
	})
	if err != nil {
		return
	}

	return &v1.DriverInfoRes{
		PhoneNumber:   out.PhoneNumber,
		Name:          out.Name,
		Gender:        out.Gender,
		Address:       out.Address,
		Rate:          out.Rate,
		ServiceCount:  out.ServiceCount,
		Status:        out.Status,
		DisableReason: out.DisableReason,
	}, nil
}
