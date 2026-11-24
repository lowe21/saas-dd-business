package driver

import (
	"context"

	"github.com/gogf/gf/v2/os/gtime"

	"saas-dd-business/api/driver/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) OrderList(ctx context.Context, req *v1.OrderListReq) (res *v1.OrderListRes, err error) {
	out, err := service.Order().ListByDriver(ctx, &dto.OrderListByDriverIn{
		DriverID: req.IdentityID,
		StartAt:  gtime.NewFromStr(req.StartAt),
		EndAt:    gtime.NewFromStr(req.EndAt),
		Status:   req.Status,
		PageNo:   req.PageNo,
		PageSize: req.PageSize,
	})
	if err != nil {
		return
	}

	list := make([]*v1.OrderItem, len(out.List))
	for i, item := range out.List {
		list[i] = &v1.OrderItem{
			OrderID:            item.OrderID,
			OriginAddress:      item.OriginAddress,
			DestinationAddress: item.DestinationAddress,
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
