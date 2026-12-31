package admin

import (
	"context"

	"saas-dd-business/api/admin/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) DriverEmploymentSignupLogList(ctx context.Context, req *v1.DriverEmploymentSignupLogListReq) (res *v1.DriverEmploymentSignupLogListRes, err error) {
	out, err := service.Driver().EmploymentSignupLogList(ctx, &dto.DriverEmploymentSignupLogListIn{
		DriverID: req.DriverID,
		RegionID: req.RegionID,
		PageNo:   req.PageNo,
		PageSize: req.PageSize,
	})
	if err != nil {
		return
	}

	list := make([]*v1.DriverEmploymentSignupLogItem, len(out.List))
	for i, item := range out.List {
		list[i] = &v1.DriverEmploymentSignupLogItem{
			OperatorID:   item.OperatorID,
			OperatorType: item.OperatorType,
			Content:      item.Content,
			CreatedAt:    item.CreatedAt.String(),
		}
	}

	return &v1.DriverEmploymentSignupLogListRes{
		List:       list,
		TotalCount: out.TotalCount,
	}, nil
}
