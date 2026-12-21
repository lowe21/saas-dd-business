package admin

import (
	"context"

	"saas-dd-business/api/admin/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) RegionOption(ctx context.Context, _ *v1.RegionOptionReq) (res *v1.RegionOptionRes, err error) {
	out, err := service.Region().Option(ctx, &dto.RegionOptionIn{})
	if err != nil {
		return
	}

	option := make([]*v1.RegionOptionItem, len(out.Option))
	for i, item := range out.Option {
		option[i] = &v1.RegionOptionItem{
			RegionID:   item.RegionID,
			RegionName: item.RegionName,
		}
	}

	return &v1.RegionOptionRes{
		Option: option,
	}, nil
}
