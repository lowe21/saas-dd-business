package driver

import (
	"context"

	"saas-dd-business/api/driver/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) OrderRealtimeInfo(ctx context.Context, req *v1.OrderRealtimeInfoReq) (res *v1.OrderRealtimeInfoRes, err error) {
	out, err := service.Order().RealTimeInfoByDriver(ctx, &dto.OrderRealtimeInfoByDriverIn{
		DriverID: req.IdentityID,
		OrderID:  req.OrderID,
	})
	if err != nil {
		return
	}

	return &v1.OrderRealtimeInfoRes{
		OriginAddress:          out.OriginAddress,
		OriginLongitude:        out.OriginLongitude,
		OriginLatitude:         out.OriginLatitude,
		DestinationAddress:     out.DestinationAddress,
		DestinationLongitude:   out.DestinationLongitude,
		DestinationLatitude:    out.DestinationLatitude,
		ModeName:               out.ModeName,
		DirectionPolicy:        out.DirectionPolicy,
		IsUploadAroundPhoto:    out.IsUploadAroundPhoto,
		IsUploadPlatePhoto:     out.IsUploadPlatePhoto,
		IsUploadVinPhoto:       out.IsUploadVinPhoto,
		IsUploadDashboardPhoto: out.IsUploadDashboardPhoto,
		IsUploadInteriorPhoto:  out.IsUploadInteriorPhoto,
		IsUploadTrunkPhoto:     out.IsUploadTrunkPhoto,
		TotalAmount:            out.TotalAmount,
		Status:                 out.Status,
	}, nil
}
