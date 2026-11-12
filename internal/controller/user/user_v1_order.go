package user

import (
	"context"

	"saas-dd-business/api/user/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) Order(ctx context.Context, req *v1.OrderReq) (res *v1.OrderRes, err error) {
	userOrderOut, err := service.User().Order(ctx, &dto.UserOrderIn{
		UserID: req.IdentityID,
	})
	if err != nil {
		return
	}

	return &v1.OrderRes{
		OrderID: userOrderOut.OrderID,
	}, nil
}
