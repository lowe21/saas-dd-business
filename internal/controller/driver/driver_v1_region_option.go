package driver

import (
	"context"

	"saas-dd-business/api/driver/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) RegionOption(ctx context.Context, _ *v1.RegionOptionReq) (res *v1.RegionOptionRes, err error) {
	regionOptionOut, err := service.Region().OptionByDriver(ctx, &dto.RegionOptionByDriverIn{})
	if err != nil {
		return
	}

	option := make([]*v1.RegionItem, len(regionOptionOut.Option))
	for i, item := range regionOptionOut.Option {
		option[i] = &v1.RegionItem{
			RegionID:   item.RegionID,
			RegionName: item.RegionName,
		}
	}

	return &v1.RegionOptionRes{
		Option: option,
	}, nil
}
