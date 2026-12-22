package admin

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"

	"github.com/lowe21/lxv/pkg/redsync"

	"saas-dd-business/api/admin/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) ConfigAdd(ctx context.Context, req *v1.ConfigAddReq) (res *v1.ConfigAddRes, err error) {
	mutex := redsync.Mutex("admin:config:add")
	if ctx, err = mutex.TryLock(ctx); err != nil {
		return
	}
	defer func() {
		_ = mutex.Unlock(context.WithoutCancel(ctx))
	}()

	in := &dto.AdminConfigAddIn{}
	if err = gconv.Scan(req, in); err != nil {
		return
	}

	out, err := service.Admin().ConfigAdd(ctx, in)
	if err != nil {
		return
	}

	return &v1.ConfigAddRes{
		RegionID: out.RegionID,
	}, nil
}
