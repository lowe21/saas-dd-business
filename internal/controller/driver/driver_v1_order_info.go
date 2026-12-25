package driver

import (
	"context"

	"saas-dd-business/api/driver/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) OrderInfo(ctx context.Context, req *v1.OrderInfoReq) (res *v1.OrderInfoRes, err error) {
	out, err := service.Order().InfoByDriver(ctx, &dto.OrderInfoByDriverIn{
		DriverID: req.IdentityID,
		OrderID:  req.OrderID,
	})
	if err != nil {
		return
	}

	return &v1.OrderInfoRes{
		UserID:               out.UserID,
		UserPhoneNumber:      out.UserPhoneNumber,
		UserName:             out.UserName,
		OriginAddress:        out.OriginAddress,
		OriginLongitude:      out.OriginLongitude,
		OriginLatitude:       out.OriginLatitude,
		DestinationAddress:   out.DestinationAddress,
		DestinationLongitude: out.DestinationLongitude,
		DestinationLatitude:  out.DestinationLatitude,
		EndAddress:           out.EndAddress,
		EndLongitude:         out.EndLongitude,
		EndLatitude:          out.EndLatitude,
		PaymentMethod:        out.PaymentMethod,
		PaymentAmount:        out.PaymentAmount,
		OrderAmount:          out.OrderAmount,
		TotalAmount:          out.TotalAmount,
		Status:               out.Status,
		CancelType:           out.CancelType,
		CancelReason:         out.CancelReason,
		PaidAt:               out.PaidAt.String(),
		CancelledAt:          out.CancelledAt.String(),
		CreatedAt:            out.CreatedAt.String(),
	}, nil
}
