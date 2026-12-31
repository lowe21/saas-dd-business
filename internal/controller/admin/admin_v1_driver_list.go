package admin

import (
	"context"

	"github.com/gogf/gf/v2/os/gtime"

	"saas-dd-business/api/admin/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) DriverList(ctx context.Context, req *v1.DriverListReq) (res *v1.DriverListRes, err error) {
	out, err := service.Driver().ListByAdmin(ctx, &dto.DriverListByAdminIn{
		StartAt:                gtime.NewFromStr(req.StartAt),
		EndAt:                  gtime.NewFromStr(req.EndAt),
		Keyword:                req.Keyword,
		RegionID:               req.RegionID,
		EmploymentType:         req.EmploymentType,
		EmploymentSignupStatus: req.EmploymentSignupStatus,
		Status:                 req.Status,
		PageNo:                 req.PageNo,
		PageSize:               req.PageSize,
	})
	if err != nil {
		return
	}

	list := make([]*v1.DriverItem, len(out.List))
	for i, item := range out.List {
		list[i] = &v1.DriverItem{
			DriverID:               item.DriverID,
			RegionID:               item.RegionID,
			RegionName:             item.RegionName,
			PhoneNumber:            item.PhoneNumber,
			Name:                   item.Name,
			Gender:                 item.Gender,
			Rate:                   item.Rate,
			ServiceCount:           item.ServiceCount,
			Balance:                item.Balance,
			EmploymentType:         item.EmploymentType,
			EmploymentSignupStatus: item.EmploymentSignupStatus,
			ExpiredAt:              item.ExpiredAt.String(),
			Status:                 item.Status,
			DisableReason:          item.DisableReason,
			CreatedAt:              item.CreatedAt.String(),
		}
	}

	return &v1.DriverListRes{
		List:       list,
		TotalCount: out.TotalCount,
	}, nil
}
