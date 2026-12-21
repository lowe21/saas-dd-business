package admin

import (
	"context"

	"saas-dd-business/api/admin/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) RegionEdit(ctx context.Context, req *v1.RegionEditReq) (res *v1.RegionEditRes, err error) {
	if _, err = service.Region().Edit(ctx, &dto.RegionEditIn{
		RegionID:    req.RegionID,
		RegionCode:  req.RegionCode,
		RegionName:  req.RegionName,
		RegionFence: req.RegionFence.Coordinates,
		Status:      req.Status,
		Sort:        req.Sort,
	}); err != nil {
		return
	}

	return &v1.RegionEditRes{}, nil
}
