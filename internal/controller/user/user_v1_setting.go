package user

import (
	"context"

	"saas-dd-business/api/user/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) Setting(ctx context.Context, req *v1.SettingReq) (res *v1.SettingRes, err error) {
	if _, err = service.User().Setting(ctx, &dto.UserSettingIn{
		UserID: req.IdentityID,
		Item:   req.Item,
		Value:  req.Value,
	}); err != nil {
		return
	}

	return &v1.SettingRes{}, nil
}
