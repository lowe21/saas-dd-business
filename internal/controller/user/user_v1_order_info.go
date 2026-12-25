package user

import (
	"context"

	"saas-dd-business/api/user/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) OrderInfo(ctx context.Context, req *v1.OrderInfoReq) (res *v1.OrderInfoRes, err error) {
	out, err := service.Order().InfoByUser(ctx, &dto.OrderInfoByUserIn{
		UserID:  req.IdentityID,
		OrderID: req.OrderID,
	})
	if err != nil {
		return
	}

	return &v1.OrderInfoRes{
		OriginAddress:        out.OriginAddress,
		OriginLongitude:      out.OriginLongitude,
		OriginLatitude:       out.OriginLatitude,
		DestinationAddress:   out.DestinationAddress,
		DestinationLongitude: out.DestinationLongitude,
		DestinationLatitude:  out.DestinationLatitude,
		EndAddress:           out.EndAddress,
		EndLongitude:         out.EndLongitude,
		EndLatitude:          out.EndLatitude,
		DriverID:             out.DriverID,
		DriverName:           out.DriverName,
		PaymentMethod:        out.PaymentMethod,
		PaymentAmount:        out.PaymentAmount,
		OrderAmount:          out.OrderAmount,
		TotalAmount:          out.TotalAmount,
		IsEvaluate:           out.IsEvaluate,
		IsInvoice:            out.IsInvoice,
		Status:               out.Status,
		PaidAt:               out.PaidAt.String(),
		CancelledAt:          out.CancelledAt.String(),
		CreatedAt:            out.CreatedAt.String(),
	}, nil
}
