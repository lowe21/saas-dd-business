package driver

import (
	"context"

	"saas-dd-business/api/driver/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) EmploymentSignupLogList(ctx context.Context, req *v1.EmploymentSignupLogListReq) (res *v1.EmploymentSignupLogListRes, err error) {
	out, err := service.Driver().EmploymentSignupLogList(ctx, &dto.DriverEmploymentSignupLogListIn{
		DriverID: req.IdentityID,
		RegionID: req.RegionID,
		PageNo:   req.PageNo,
		PageSize: req.PageSize,
	})
	if err != nil {
		return
	}

	list := make([]*v1.EmploymentSignupLogItem, len(out.List))
	for i, item := range out.List {
		list[i] = &v1.EmploymentSignupLogItem{
			OperatorID:   item.OperatorID,
			OperatorType: item.OperatorType,
			Content:      item.Content,
			CreatedAt:    item.CreatedAt.String(),
		}
	}

	return &v1.EmploymentSignupLogListRes{
		List:       list,
		TotalCount: out.TotalCount,
	}, nil
}
