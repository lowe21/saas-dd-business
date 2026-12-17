package admin

import (
	"context"

	"github.com/gogf/gf/v2/os/gtime"

	"saas-dd-business/api/admin/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) DriverApplicationList(ctx context.Context, req *v1.DriverApplicationListReq) (res *v1.DriverApplicationListRes, err error) {
	out, err := service.Driver().ApplicationListByAdmin(ctx, &dto.DriverApplicationListByAdminIn{
		StartAt:  gtime.NewFromStr(req.StartAt),
		EndAt:    gtime.NewFromStr(req.EndAt),
		Keyword:  req.Keyword,
		RegionID: req.RegionID,
		Status:   req.Status,
		PageNo:   req.PageNo,
		PageSize: req.PageSize,
	})
	if err != nil {
		return
	}

	list := make([]*v1.DriverApplicationItem, len(out.List))
	for i, item := range out.List {
		list[i] = &v1.DriverApplicationItem{
			ApplicationID: item.ApplicationID,
			RegionName:    item.RegionName,
			Name:          item.Name,
			Gender:        item.Gender,
			Status:        item.Status,
			RejectReason:  item.RejectReason,
			CreatedAt:     item.CreatedAt.String(),
		}
	}

	return &v1.DriverApplicationListRes{
		List:       list,
		TotalCount: out.TotalCount,
	}, nil
}
