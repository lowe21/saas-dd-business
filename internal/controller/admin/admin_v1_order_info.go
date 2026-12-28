package admin

import (
	"context"

	"saas-dd-business/api/admin/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) OrderInfo(ctx context.Context, req *v1.OrderInfoReq) (res *v1.OrderInfoRes, err error) {
	out, err := service.Order().InfoByAdmin(ctx, &dto.OrderInfoByAdminIn{
		OrderID: req.OrderID,
	})
	if err != nil {
		return
	}

	return &v1.OrderInfoRes{
		OrderType:            out.OrderType,
		OrderSource:          out.OrderSource,
		RegionName:           out.RegionName,
		OrdererPhoneNumber:   out.OrdererPhoneNumber,
		OrdererName:          out.OrdererName,
		PassengerPhoneNumber: out.PassengerPhoneNumber,
		PassengerName:        out.PassengerName,
		OriginAddress:        out.OriginAddress,
		OriginLongitude:      out.OriginLongitude,
		OriginLatitude:       out.OriginLatitude,
		DestinationAddress:   out.DestinationAddress,
		DestinationLongitude: out.DestinationLongitude,
		DestinationLatitude:  out.DestinationLatitude,
		EndAddress:           out.EndAddress,
		EndLongitude:         out.EndLongitude,
		EndLatitude:          out.EndLatitude,
		EstimateID:           out.EstimateID,
		ModeName:             out.ModeName,
		DispatchPolicy:       out.DispatchPolicy,
		DriverPhoneNumber:    out.DriverPhoneNumber,
		DriverName:           out.DriverName,
		PaymentType:          out.PaymentType,
		PaymentMethod:        out.PaymentMethod,
		PaymentAmount:        out.PaymentAmount,
		OrderAmount:          out.OrderAmount,
		TotalAmount:          out.TotalAmount,
		IsEvaluate:           out.IsEvaluate,
		IsInvoice:            out.IsInvoice,
		Status:               out.Status,
		CancelType:           out.CancelType,
		CancelReason:         out.CancelReason,
		DispatchingAt:        out.DispatchingAt.String(),
		AcceptedAt:           out.AcceptedAt.String(),
		GoingOriginAt:        out.GoingOriginAt.String(),
		ArrivedOriginAt:      out.ArrivedOriginAt.String(),
		WaitingAt:            out.WaitingAt.String(),
		DrivingAt:            out.DrivingAt.String(),
		ArrivedDestinationAt: out.ArrivedDestinationAt.String(),
		PaidAt:               out.PaidAt.String(),
		CancelledAt:          out.CancelledAt.String(),
		CreatedAt:            out.CreatedAt.String(),
	}, nil
}
