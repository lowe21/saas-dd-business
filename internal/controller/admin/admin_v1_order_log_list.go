package admin

import (
	"context"

	"saas-dd-business/api/admin/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) OrderLogList(ctx context.Context, req *v1.OrderLogListReq) (res *v1.OrderLogListRes, err error) {
	out, err := service.Order().LogList(ctx, &dto.OrderLogListIn{
		OrderID:  req.OrderID,
		PageNo:   req.PageNo,
		PageSize: req.PageSize,
	})
	if err != nil {
		return
	}

	list := make([]*v1.OrderLogItem, len(out.List))
	for i, item := range out.List {
		list[i] = &v1.OrderLogItem{
			OperatorID:   item.OperatorID,
			OperatorType: item.OperatorType,
			OperatorName: item.OperatorName,
			Content:      item.Content,
			Longitude:    item.Longitude,
			Latitude:     item.Latitude,
			CreatedAt:    item.CreatedAt.String(),
		}
	}

	return &v1.OrderLogListRes{
		List:       list,
		TotalCount: out.TotalCount,
	}, nil
}
