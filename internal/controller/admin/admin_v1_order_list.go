package admin

import (
	"context"

	"github.com/gogf/gf/v2/os/gtime"

	"saas-dd-business/api/admin/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) OrderList(ctx context.Context, req *v1.OrderListReq) (res *v1.OrderListRes, err error) {
	out, err := service.Order().ListByAdmin(ctx, &dto.OrderListByAdminIn{
		StartAt:     gtime.NewFromStr(req.StartAt),
		EndAt:       gtime.NewFromStr(req.EndAt),
		Keyword:     req.Keyword,
		OrderType:   req.OrderType,
		OrderSource: req.OrderSource,
		RegionID:    req.RegionID,
		Status:      req.Status,
		PageNo:      req.PageNo,
		PageSize:    req.PageSize,
	})
	if err != nil {
		return
	}

	list := make([]*v1.OrderItem, len(out.List))
	for i, item := range out.List {
		list[i] = &v1.OrderItem{
			OrderID:            item.OrderID,
			OrderType:          item.OrderType,
			OrderSource:        item.OrderSource,
			RegionName:         item.RegionName,
			UserPhoneNumber:    item.UserPhoneNumber,
			UserName:           item.UserName,
			OriginAddress:      item.OriginAddress,
			DestinationAddress: item.DestinationAddress,
			DriverPhoneNumber:  item.DriverPhoneNumber,
			DriverName:         item.DriverName,
			TotalAmount:        item.TotalAmount,
			Status:             item.Status,
			CreatedAt:          item.CreatedAt.String(),
		}
	}

	return &v1.OrderListRes{
		List:       list,
		TotalCount: out.TotalCount,
	}, nil
}
