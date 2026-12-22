package admin

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"

	"saas-dd-business/api/admin/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) ConfigEdit(ctx context.Context, req *v1.ConfigEditReq) (res *v1.ConfigEditRes, err error) {
	in := &dto.AdminConfigEditIn{}
	if err = gconv.Scan(req, in); err != nil {
		return
	}

	if _, err = service.Admin().ConfigEdit(ctx, in); err != nil {
		return
	}

	return &v1.ConfigEditRes{}, nil
}
