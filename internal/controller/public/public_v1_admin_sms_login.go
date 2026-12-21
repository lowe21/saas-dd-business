package public

import (
	"context"

	"saas-dd-business/api/public/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) AdminSMSLogin(ctx context.Context, req *v1.AdminSMSLoginReq) (res *v1.AdminSMSLoginRes, err error) {
	out, err := service.Admin().SMSLogin(ctx, &dto.AdminSMSLoginIn{
		PhoneNumber: req.PhoneNumber,
		SMSCode:     req.SMSCode,
	})
	if err != nil {
		return
	}

	return &v1.AdminSMSLoginRes{
		Token:      out.Token,
		Expires:    out.Expires.String(),
		SessionKey: out.SessionKey,
	}, nil
}
