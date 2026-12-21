package admin

import (
	"context"

	"github.com/lowe21/lxv/pkg/redsync"

	"saas-dd-business/api/admin/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) RegionAdd(ctx context.Context, req *v1.RegionAddReq) (res *v1.RegionAddRes, err error) {
	mutex := redsync.Mutex("admin:region:add")
	if ctx, err = mutex.TryLock(ctx); err != nil {
		return
	}
	defer func() {
		_ = mutex.Unlock(context.WithoutCancel(ctx))
	}()

	out, err := service.Region().Add(ctx, &dto.RegionAddIn{
		RegionCode:  req.RegionCode,
		RegionName:  req.RegionName,
		RegionFence: req.RegionFence.Coordinates,
		Status:      req.Status,
		Sort:        req.Sort,
	})
	if err != nil {
		return
	}

	return &v1.RegionAddRes{
		RegionID: out.RegionID,
	}, nil
}
