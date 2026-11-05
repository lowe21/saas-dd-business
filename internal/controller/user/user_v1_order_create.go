package user

import (
	"context"

	"saas-dd-business/api/user/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) OrderCreate(ctx context.Context, req *v1.OrderCreateReq) (res *v1.OrderCreateRes, err error) {
	orderCreateByUserOut, err := service.Order().CreateByUser(ctx, &dto.OrderCreateByUserIn{
		UserID:               req.IdentityID,
		OrderType:            req.OrderType,
		PassengerPhoneNumber: req.PassengerPhoneNumber,
		OriginAddress:        req.OriginAddress,
		OriginLongitude:      req.OriginLongitude,
		OriginLatitude:       req.OriginLatitude,
		DestinationAddress:   req.DestinationAddress,
		DestinationLongitude: req.DestinationLongitude,
		DestinationLatitude:  req.DestinationLatitude,
		EstimateID:           req.EstimateID,
		PaymentType:          req.PaymentType,
	})
	if err != nil {
		return
	}

	return &v1.OrderCreateRes{
		OrderID: orderCreateByUserOut.OrderID,
	}, nil
}
