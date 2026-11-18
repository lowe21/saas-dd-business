package driver

import (
	"context"

	"github.com/gogf/gf/v2/text/gstr"

	"saas-dd-business/api/driver/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) BasicInfo(ctx context.Context, req *v1.BasicInfoReq) (res *v1.BasicInfoRes, err error) {
	driverInfoOut, err := service.Driver().Info(ctx, &dto.DriverInfoIn{
		DriverID: req.IdentityID,
	})
	if err != nil {
		return
	}

	return &v1.BasicInfoRes{
		PhoneNumber:  gstr.HideStr(driverInfoOut.PhoneNumber, 40, "*"),
		Name:         driverInfoOut.Name,
		Gender:       driverInfoOut.Gender,
		Rate:         driverInfoOut.Rate,
		ServiceCount: driverInfoOut.ServiceCount,
		Status:       driverInfoOut.Status,
	}, nil
}
