package user

import (
	"context"

	"saas-dd-business/api/user/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) OrderCurrent(ctx context.Context, req *v1.OrderCurrentReq) (res *v1.OrderCurrentRes, err error) {
	userOrderCurrentOut, err := service.User().OrderCurrent(ctx, &dto.UserOrderCurrentIn{
		UserID: req.IdentityID,
	})
	if err != nil {
		return
	}

	return &v1.OrderCurrentRes{
		OrderID: userOrderCurrentOut.OrderID,
	}, nil
}
