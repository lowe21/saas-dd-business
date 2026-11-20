package user

import (
	"context"

	"saas-dd-business/api/user/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) OrderRealtimeInfo(ctx context.Context, req *v1.OrderRealtimeInfoReq) (res *v1.OrderRealtimeInfoRes, err error) {
	out, err := service.Order().RealTimeInfoByUser(ctx, &dto.OrderRealtimeInfoByUserIn{
		UserID:  req.IdentityID,
		OrderID: req.OrderID,
	})
	if err != nil {
		return
	}

	feeDetails := make([]*v1.OrderRealtimeFeeItem, len(out.FeeDetails))
	for i, feeItem := range out.FeeDetails {
		feeDetails[i] = &v1.OrderRealtimeFeeItem{
			FeeCode:     feeItem.FeeCode,
			FeeName:     feeItem.FeeName,
			FeeDescribe: feeItem.FeeDescribe,
			FeeAmount:   feeItem.FeeAmount,
		}
	}

	driverInfo := (*v1.OrderDriverInfo)(nil)
	if out.DriverInfo != nil {
		driverInfo = &v1.OrderDriverInfo{
			DriverID:     out.DriverInfo.DriverID,
			PhoneNumber:  out.DriverInfo.PhoneNumber,
			Name:         out.DriverInfo.Name,
			Rate:         out.DriverInfo.Rate,
			ServiceCount: out.DriverInfo.ServiceCount,
		}
	}

	driverLocation := (*v1.OrderDriverLocation)(nil)
	if out.DriverLocation != nil {
		driverLocation = &v1.OrderDriverLocation{
			Longitude: out.DriverLocation.Longitude,
			Latitude:  out.DriverLocation.Latitude,
		}
	}

	return &v1.OrderRealtimeInfoRes{
		OriginAddress:        out.OriginAddress,
		OriginLongitude:      out.OriginLongitude,
		OriginLatitude:       out.OriginLatitude,
		DestinationAddress:   out.DestinationAddress,
		DestinationLongitude: out.DestinationLongitude,
		DestinationLatitude:  out.DestinationLatitude,
		FeeDetails:           feeDetails,
		TotalAmount:          out.TotalAmount,
		Status:               out.Status,
		DriverInfo:           driverInfo,
		DriverLocation:       driverLocation,
	}, nil
}
