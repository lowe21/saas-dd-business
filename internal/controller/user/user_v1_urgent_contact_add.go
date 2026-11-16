package user

import (
	"context"

	"saas-dd-business/api/user/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) UrgentContactAdd(ctx context.Context, req *v1.UrgentContactAddReq) (res *v1.UrgentContactAddRes, err error) {
	if _, err = service.User().UrgentContactAdd(ctx, &dto.UserUrgentContactAddIn{
		UserID:      req.IdentityID,
		PhoneNumber: req.PhoneNumber,
		Name:        req.Name,
	}); err != nil {
		return
	}

	return &v1.UrgentContactAddRes{}, nil
}
