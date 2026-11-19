package driver

import (
	"context"

	"saas-dd-business/api/driver/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) AccountInfo(ctx context.Context, req *v1.AccountInfoReq) (res *v1.AccountInfoRes, err error) {
	driverAccountInfoOut, err := service.Driver().AccountInfo(ctx, &dto.DriverAccountInfoIn{
		DriverID: req.IdentityID,
	})
	if err != nil {
		return
	}

	return &v1.AccountInfoRes{
		Balance:           driverAccountInfoOut.Balance,
		WithdrawingAmount: driverAccountInfoOut.WithdrawingAmount,
		WithdrawnAmount:   driverAccountInfoOut.WithdrawnAmount,
		TotalOrderCount:   driverAccountInfoOut.TotalOrderCount,
		TotalIncomeAmount: driverAccountInfoOut.TotalIncomeAmount,
	}, nil
}
