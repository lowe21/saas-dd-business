package user

import (
	"context"

	"saas-dd-business/api/user/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) WechatLogin(ctx context.Context, req *v1.WechatLoginReq) (res *v1.WechatLoginRes, err error) {
	out, err := service.User().WechatLogin(ctx, &dto.WechatLoginIn{
		Code:          req.Code,
		EncryptedData: req.EncryptedData,
		IV:            req.IV,
	})
	if err != nil {
		return
	}

	return &v1.WechatLoginRes{
		Token:      out.Token,
		Expires:    out.Expires.String(),
		SessionKey: out.SessionKey,
	}, nil
}
