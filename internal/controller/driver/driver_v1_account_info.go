package driver

import (
	"context"

	"saas-dd-business/api/driver/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) AccountInfo(ctx context.Context, req *v1.AccountInfoReq) (res *v1.AccountInfoRes, err error) {
	out, err := service.Driver().AccountInfo(ctx, &dto.DriverAccountInfoIn{
		DriverID: req.IdentityID,
	})
	if err != nil {
		return
	}

	return &v1.AccountInfoRes{
		Balance:           out.Balance,
		WithdrawingAmount: out.WithdrawingAmount,
		WithdrawnAmount:   out.WithdrawnAmount,
		TotalOrderCount:   out.TotalOrderCount,
		TotalIncomeAmount: out.TotalIncomeAmount,
	}, nil
}
