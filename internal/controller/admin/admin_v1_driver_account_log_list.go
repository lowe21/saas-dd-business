package admin

import (
	"context"

	"saas-dd-business/api/admin/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) DriverAccountLogList(ctx context.Context, req *v1.DriverAccountLogListReq) (res *v1.DriverAccountLogListRes, err error) {
	out, err := service.Driver().AccountLogList(ctx, &dto.DriverAccountLogListIn{
		DriverID: req.DriverID,
		PageNo:   req.PageNo,
		PageSize: req.PageSize,
	})
	if err != nil {
		return
	}

	list := make([]*v1.DriverAccountLogItem, len(out.List))
	for i, item := range out.List {
		list[i] = &v1.DriverAccountLogItem{
			OperatorID:   item.OperatorID,
			OperatorType: item.OperatorType,
			OperatorName: item.OperatorName,
			Type:         item.Type,
			Amount:       item.Amount,
			Describe:     item.Describe,
			RelatedID:    item.RelatedID,
			CreatedAt:    item.CreatedAt.String(),
		}
	}

	return &v1.DriverAccountLogListRes{
		List:       list,
		TotalCount: out.TotalCount,
	}, nil
}
