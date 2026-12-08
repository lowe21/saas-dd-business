package public

import (
	"context"

	"saas-dd-business/api/public/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) UserWechatLogin(ctx context.Context, req *v1.UserWechatLoginReq) (res *v1.UserWechatLoginRes, err error) {
	out, err := service.User().WechatLogin(ctx, &dto.UserWechatLoginIn{
		Code:          req.Code,
		EncryptedData: req.EncryptedData,
		IV:            req.IV,
	})
	if err != nil {
		return
	}

	return &v1.UserWechatLoginRes{
		Token:      out.Token,
		Expires:    out.Expires.String(),
		SessionKey: out.SessionKey,
	}, nil
}
