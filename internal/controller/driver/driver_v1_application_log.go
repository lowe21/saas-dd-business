package driver

import (
	"context"

	"saas-dd-business/api/driver/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) ApplicationLog(ctx context.Context, req *v1.ApplicationLogReq) (res *v1.ApplicationLogRes, err error) {
	driverApplicationInfoOut, err := service.Driver().ApplicationInfoOrNil(ctx, &dto.DriverApplicationInfoIn{
		ApplicationID: req.ApplicationID,
	})
	if err != nil {
		return
	}
	if driverApplicationInfoOut == nil || driverApplicationInfoOut.DriverID != req.IdentityID {
		res = &v1.ApplicationLogRes{}
		return
	}

	driverApplicationLogOut, err := service.Driver().ApplicationLog(ctx, &dto.DriverApplicationLogIn{
		ApplicationID: req.ApplicationID,
	})
	if err != nil {
		return
	}

	list := make([]*v1.ApplicationLogItem, len(driverApplicationLogOut.List))
	for i, item := range driverApplicationLogOut.List {
		list[i] = &v1.ApplicationLogItem{
			OperatorID:   item.OperatorID,
			OperatorType: item.OperatorType,
			OperatorName: item.OperatorName,
			Title:        item.Title,
			Content:      item.Content,
			CreatedAt:    item.CreatedAt.String(),
		}
	}

	return &v1.ApplicationLogRes{
		List: list,
	}, nil
}
