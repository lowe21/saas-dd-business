package user

import (
	"context"

	"saas-dd-business/api/user/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) UrgentContactList(ctx context.Context, req *v1.UrgentContactListReq) (res *v1.UrgentContactListRes, err error) {
	userUrgentContactListOut, err := service.User().UrgentContactList(ctx, &dto.UserUrgentContactListIn{
		UserID: req.IdentityID,
	})
	if err != nil {
		return
	}

	list := make([]*v1.UrgentContactItem, len(userUrgentContactListOut.List))
	for i, item := range userUrgentContactListOut.List {
		list[i] = &v1.UrgentContactItem{
			PhoneNumber: item.PhoneNumber,
			Name:        item.Name,
		}
	}

	return &v1.UrgentContactListRes{
		List: list,
	}, nil
}
