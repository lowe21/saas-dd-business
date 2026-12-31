package driver

import (
	"context"

	"saas-dd-business/api/driver/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) AccountLogList(ctx context.Context, req *v1.AccountLogListReq) (res *v1.AccountLogListRes, err error) {
	out, err := service.Driver().AccountLogList(ctx, &dto.DriverAccountLogListIn{
		DriverID: req.IdentityID,
		PageNo:   req.PageNo,
		PageSize: req.PageSize,
	})
	if err != nil {
		return
	}

	list := make([]*v1.AccountLogItem, len(out.List))
	for i, item := range out.List {
		list[i] = &v1.AccountLogItem{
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

	return &v1.AccountLogListRes{
		List:       list,
		TotalCount: out.TotalCount,
	}, nil
}
