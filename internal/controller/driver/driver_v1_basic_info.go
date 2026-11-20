package driver

import (
	"context"

	"github.com/gogf/gf/v2/text/gstr"

	"saas-dd-business/api/driver/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) BasicInfo(ctx context.Context, req *v1.BasicInfoReq) (res *v1.BasicInfoRes, err error) {
	out, err := service.Driver().Info(ctx, &dto.DriverInfoIn{
		DriverID: req.IdentityID,
	})
	if err != nil {
		return
	}

	return &v1.BasicInfoRes{
		PhoneNumber:  gstr.HideStr(out.PhoneNumber, 40, "*"),
		Name:         out.Name,
		Gender:       out.Gender,
		Rate:         out.Rate,
		ServiceCount: out.ServiceCount,
		Status:       out.Status,
	}, nil
}
