package user

import (
	"context"

	"saas-dd-business/api/user/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) OrderInfo(ctx context.Context, req *v1.OrderInfoReq) (res *v1.OrderInfoRes, err error) {
	orderInfoOut, err := service.Order().InfoByUser(ctx, &dto.OrderInfoByUserIn{
		UserID:  req.IdentityID,
		OrderID: req.OrderID,
	})
	if err != nil {
		return
	}

	return &v1.OrderInfoRes{
		OriginAddress:        orderInfoOut.OriginAddress,
		OriginLongitude:      orderInfoOut.OriginLongitude,
		OriginLatitude:       orderInfoOut.OriginLatitude,
		DestinationAddress:   orderInfoOut.DestinationAddress,
		DestinationLongitude: orderInfoOut.DestinationLongitude,
		DestinationLatitude:  orderInfoOut.DestinationLatitude,
		EndAddress:           orderInfoOut.EndAddress,
		EndLongitude:         orderInfoOut.EndLongitude,
		EndLatitude:          orderInfoOut.EndLatitude,
		DriverID:             orderInfoOut.DriverID,
		DriverName:           orderInfoOut.DriverName,
		PaymentMethod:        orderInfoOut.PaymentMethod,
		PaymentAmount:        orderInfoOut.PaymentAmount,
		TotalAmount:          orderInfoOut.TotalAmount,
		IsEvaluate:           orderInfoOut.IsEvaluate,
		IsInvoice:            orderInfoOut.IsInvoice,
		Status:               orderInfoOut.Status,
		PaidAt:               orderInfoOut.PaidAt.String(),
		CancelledAt:          orderInfoOut.CancelledAt.String(),
		CreatedAt:            orderInfoOut.CreatedAt.String(),
	}, nil
}
