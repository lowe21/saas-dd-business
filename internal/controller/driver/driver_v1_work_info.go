package driver

import (
	"context"

	"saas-dd-business/api/driver/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) WorkInfo(ctx context.Context, req *v1.WorkInfoReq) (res *v1.WorkInfoRes, err error) {
	driverWorkInfoOut, err := service.Driver().WorkInfo(ctx, &dto.DriverWorkInfoIn{
		DriverID: req.IdentityID,
	})
	if err != nil {
		return
	}

	return &v1.WorkInfoRes{
		OrderID:  driverWorkInfoOut.OrderID,
		RegionID: driverWorkInfoOut.RegionID,
		IsOnline: driverWorkInfoOut.IsOnline,
		Status:   driverWorkInfoOut.Status,
	}, nil
}
