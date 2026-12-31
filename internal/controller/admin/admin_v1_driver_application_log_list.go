package admin

import (
	"context"

	"saas-dd-business/api/admin/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) DriverApplicationLogList(ctx context.Context, req *v1.DriverApplicationLogListReq) (res *v1.DriverApplicationLogListRes, err error) {
	out, err := service.Driver().ApplicationLogList(ctx, &dto.DriverApplicationLogListIn{
		ApplicationID: req.ApplicationID,
	})
	if err != nil {
		return
	}

	list := make([]*v1.DriverApplicationLogItem, len(out.List))
	for i, item := range out.List {
		list[i] = &v1.DriverApplicationLogItem{
			OperatorID:   item.OperatorID,
			OperatorType: item.OperatorType,
			OperatorName: item.OperatorName,
			Title:        item.Title,
			Content:      item.Content,
			CreatedAt:    item.CreatedAt.String(),
		}
	}

	return &v1.DriverApplicationLogListRes{
		List: list,
	}, nil
}
