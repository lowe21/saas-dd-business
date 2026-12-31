package admin

import (
	"context"

	"saas-dd-business/api/admin/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) DriverAccountInfo(ctx context.Context, req *v1.DriverAccountInfoReq) (res *v1.DriverAccountInfoRes, err error) {
	out, err := service.Driver().AccountInfoByAdmin(ctx, &dto.DriverAccountInfoByAdminIn{
		DriverID: req.DriverID,
	})
	if err != nil {
		return
	}

	return &v1.DriverAccountInfoRes{
		Balance:           out.Balance,
		WithdrawingAmount: out.WithdrawingAmount,
		WithdrawnAmount:   out.WithdrawnAmount,
		TotalOrderCount:   out.TotalOrderCount,
		TotalIncomeAmount: out.TotalIncomeAmount,
	}, nil
}
