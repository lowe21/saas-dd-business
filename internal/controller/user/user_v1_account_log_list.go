package user

import (
	"context"

	"saas-dd-business/api/user/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) AccountLogList(ctx context.Context, req *v1.AccountLogListReq) (res *v1.AccountLogListRes, err error) {
	out, err := service.User().AccountLogList(ctx, &dto.UserAccountLogListIn{
		UserID:   req.IdentityID,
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
