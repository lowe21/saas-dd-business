package driver

import (
	"context"

	"saas-dd-business/api/driver/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) EmploymentList(ctx context.Context, req *v1.EmploymentListReq) (res *v1.EmploymentListRes, err error) {
	out, err := service.Driver().EmploymentList(ctx, &dto.DriverEmploymentListIn{
		RegionID: req.RegionID,
	})
	if err != nil {
		return
	}

	list := make([]*v1.EmploymentItem, len(out.List))
	for i, item := range out.List {
		list[i] = &v1.EmploymentItem{
			EmploymentID:    item.EmploymentID,
			EmploymentType:  item.EmploymentType,
			MonthlyFee:      item.MonthlyFee,
			CommissionRatio: item.CommissionRatio,
			CommissionFee:   item.CommissionFee,
			Status:          item.Status,
		}
	}

	return &v1.EmploymentListRes{
		List: list,
	}, nil
}
