package admin

import (
	"context"

	"saas-dd-business/api/admin/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) RegionList(ctx context.Context, req *v1.RegionListReq) (res *v1.RegionListRes, err error) {
	out, err := service.Region().List(ctx, &dto.RegionListIn{
		PageNo:   req.PageNo,
		PageSize: req.PageSize,
	})
	if err != nil {
		return
	}

	list := make([]*v1.RegionItem, len(out.List))
	for i, item := range out.List {
		list[i] = &v1.RegionItem{
			RegionID:   item.RegionID,
			RegionName: item.RegionName,
			Status:     item.Status,
			Sort:       item.Sort,
			CreatedAt:  item.CreatedAt.String(),
		}
	}

	return &v1.RegionListRes{
		List:       list,
		TotalCount: out.TotalCount,
	}, nil
}
