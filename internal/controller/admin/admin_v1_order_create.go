package admin

import (
	"context"

	"saas-dd-business/api/admin/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) OrderCreate(ctx context.Context, req *v1.OrderCreateReq) (res *v1.OrderCreateRes, err error) {
	out, err := service.Order().CreateByAdmin(ctx, &dto.OrderCreateByAdminIn{
		AdminID:              req.IdentityID,
		RegionID:             req.RegionID,
		ModeID:               req.ModeID,
		UserPhoneNumber:      req.UserPhoneNumber,
		OriginAddress:        req.OriginAddress,
		OriginLongitude:      req.OriginLongitude,
		OriginLatitude:       req.OriginLatitude,
		DestinationAddress:   req.DestinationAddress,
		DestinationLongitude: req.DestinationLongitude,
		DestinationLatitude:  req.DestinationLatitude,
		EstimateID:           req.EstimateID,
		DispatchPolicy:       req.DispatchPolicy,
	})
	if err != nil {
		return
	}

	return &v1.OrderCreateRes{
		OrderID: out.OrderID,
	}, nil
}
