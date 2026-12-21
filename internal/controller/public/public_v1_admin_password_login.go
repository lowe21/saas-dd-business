package public

import (
	"context"

	"github.com/lowe21/lxv/pkg/redsync"

	"saas-dd-business/api/public/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) AdminPasswordLogin(ctx context.Context, req *v1.AdminPasswordLoginReq) (res *v1.AdminPasswordLoginRes, err error) {
	mutex := redsync.Mutex("admin:login:" + req.PhoneNumber)
	if ctx, err = mutex.TryLock(ctx); err != nil {
		return
	}
	defer func() {
		_ = mutex.Unlock(context.WithoutCancel(ctx))
	}()

	out, err := service.Admin().PasswordLogin(ctx, &dto.AdminPasswordLoginIn{
		PhoneNumber: req.PhoneNumber,
		Password:    req.Password,
	})
	if err != nil {
		return
	}

	return &v1.AdminPasswordLoginRes{
		Token:      out.Token,
		Expires:    out.Expires.String(),
		SessionKey: out.SessionKey,
	}, nil
}
