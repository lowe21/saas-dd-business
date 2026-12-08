package public

import (
	"context"

	"saas-dd-business/api/public/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) DriverWechatLogin(ctx context.Context, req *v1.DriverWechatLoginReq) (res *v1.DriverWechatLoginRes, err error) {
	out, err := service.Driver().WechatLogin(ctx, &dto.DriverWechatLoginIn{
		Code:          req.Code,
		EncryptedData: req.EncryptedData,
		IV:            req.IV,
	})
	if err != nil {
		return
	}

	return &v1.DriverWechatLoginRes{
		Token:      out.Token,
		Expires:    out.Expires.String(),
		SessionKey: out.SessionKey,
	}, nil
}
