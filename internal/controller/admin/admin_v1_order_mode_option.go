package admin

import (
	"context"

	"saas-dd-business/api/admin/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) OrderModeOption(ctx context.Context, req *v1.OrderModeOptionReq) (res *v1.OrderModeOptionRes, err error) {
	out, err := service.Order().ModelOption(ctx, &dto.OrderModeOptionIn{
		RegionID: req.RegionID,
	})
	if err != nil {
		return
	}

	option := make([]*v1.OrderModeOptionItem, len(out.Option))
	for i, item := range out.Option {
		option[i] = &v1.OrderModeOptionItem{
			ModeID:   item.ModeID,
			ModeName: item.ModeName,
		}
	}

	return &v1.OrderModeOptionRes{
		Option: option,
	}, nil
}
