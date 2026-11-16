package user

import (
	"context"

	"saas-dd-business/api/user/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) UrgentContactDelete(ctx context.Context, req *v1.UrgentContactDeleteReq) (res *v1.UrgentContactDeleteRes, err error) {
	if _, err = service.User().UrgentContactDelete(ctx, &dto.UserUrgentContactDeleteIn{
		UserID:      req.IdentityID,
		PhoneNumber: req.PhoneNumber,
	}); err != nil {
		return
	}

	return &v1.UrgentContactDeleteRes{}, nil
}
