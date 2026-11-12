package user

import (
	"context"

	"github.com/gogf/gf/v2/os/gtime"

	"saas-dd-business/api/user/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) OrderList(ctx context.Context, req *v1.OrderListReq) (res *v1.OrderListRes, err error) {
	orderListOut, err := service.Order().ListByUser(ctx, &dto.OrderListByUserIn{
		UserID:   req.IdentityID,
		StartAt:  gtime.NewFromStr(req.StartAt),
		EndAt:    gtime.NewFromStr(req.EndAt),
		Status:   req.Status,
		PageNo:   req.PageNo,
		PageSize: req.PageSize,
	})
	if err != nil {
		return
	}

	list := make([]*v1.OrderItem, len(orderListOut.List))
	for i, item := range orderListOut.List {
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
		TotalCount: orderListOut.TotalCount,
	}, nil
}
