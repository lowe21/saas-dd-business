package user

import (
	"context"

	"saas-dd-business/api/user/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) SettingChange(ctx context.Context, req *v1.SettingChangeReq) (res *v1.SettingChangeRes, err error) {
	if _, err = service.User().SettingChange(ctx, &dto.UserSettingChangeIn{
		UserID: req.IdentityID,
		Item:   req.Item,
		Value:  req.Value,
	}); err != nil {
		return
	}

	return &v1.SettingChangeRes{}, nil
}
