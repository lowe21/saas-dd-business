package user

import (
	"context"

	"saas-dd-business/api/user/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) AccountInfo(ctx context.Context, req *v1.AccountInfoReq) (res *v1.AccountInfoRes, err error) {
	userAccountInfoOut, err := service.User().AccountInfo(ctx, &dto.UserAccountInfoIn{
		UserID: req.IdentityID,
	})
	if err != nil {
		return
	}

	return &v1.AccountInfoRes{
		Balance:            userAccountInfoOut.Balance,
		TotalOrderCount:    userAccountInfoOut.TotalOrderCount,
		TotalPaymentAmount: userAccountInfoOut.TotalPaymentAmount,
	}, nil
}
