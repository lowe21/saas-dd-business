package admin

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"

	"saas-dd-business/api/admin/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) ConfigInfo(ctx context.Context, req *v1.ConfigInfoReq) (res *v1.ConfigInfoRes, err error) {
	out, err := service.Admin().ConfigInfo(ctx, &dto.AdminConfigInfoIn{
		RegionID: req.RegionID,
	})
	if err != nil {
		return
	}

	if err = gconv.Scan(out, &res); err != nil {
		return
	}

	return res, nil
}
