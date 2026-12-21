package public

import (
	"context"

	"github.com/lowe21/lxv/pkg/redsync"

	"saas-dd-business/api/public/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) AdminSMSCode(ctx context.Context, req *v1.AdminSMSCodeReq) (res *v1.AdminSMSCodeRes, err error) {
	mutex := redsync.Mutex("admin:sms:code:" + req.PhoneNumber)
	if ctx, err = mutex.TryLock(ctx); err != nil {
		return
	}
	defer func() {
		_ = mutex.Unlock(context.WithoutCancel(ctx))
	}()

	out, err := service.Admin().SMSCode(ctx, &dto.AdminSMSCodeIn{
		PhoneNumber: req.PhoneNumber,
	})
	if err != nil {
		return
	}

	return &v1.AdminSMSCodeRes{
		Interval: out.Interval,
	}, nil
}
