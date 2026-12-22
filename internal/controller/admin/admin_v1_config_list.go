package admin

import (
	"context"

	"saas-dd-business/api/admin/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) ConfigList(ctx context.Context, req *v1.ConfigListReq) (res *v1.ConfigListRes, err error) {
	out, err := service.Admin().ConfigList(ctx, &dto.AdminConfigListIn{
		PageNo:   req.PageNo,
		PageSize: req.PageSize,
	})
	if err != nil {
		return
	}

	list := make([]*v1.ConfigItem, len(out.List))
	for i, item := range out.List {
		list[i] = &v1.ConfigItem{
			RegionID:   item.RegionID,
			RegionName: item.RegionName,
			Status:     item.Status,
			Sort:       item.Sort,
			CreatedAt:  item.CreatedAt.String(),
		}
	}

	return &v1.ConfigListRes{
		List:       list,
		TotalCount: out.TotalCount,
	}, nil
}
