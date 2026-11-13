package user

import (
	"context"

	"saas-dd-business/api/user/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) OrderRealtimeInfo(ctx context.Context, req *v1.OrderRealtimeInfoReq) (res *v1.OrderRealtimeInfoRes, err error) {
	orderRealtimeInfoOut, err := service.Order().RealTimeInfoByUser(ctx, &dto.OrderRealtimeInfoByUserIn{
		UserID:  req.IdentityID,
		OrderID: req.OrderID,
	})
	if err != nil {
		return
	}

	driverInfo := (*v1.OrderDriverInfo)(nil)
	if orderRealtimeInfoOut.DriverInfo != nil {
		driverInfo = &v1.OrderDriverInfo{
			DriverID:     orderRealtimeInfoOut.DriverInfo.DriverID,
			PhoneNumber:  orderRealtimeInfoOut.DriverInfo.PhoneNumber,
			Name:         orderRealtimeInfoOut.DriverInfo.Name,
			Rate:         orderRealtimeInfoOut.DriverInfo.Rate,
			ServiceCount: orderRealtimeInfoOut.DriverInfo.ServiceCount,
		}
	}

	driverLocation := (*v1.OrderDriverLocation)(nil)
	if orderRealtimeInfoOut.DriverLocation != nil {
		driverLocation = &v1.OrderDriverLocation{
			Longitude: orderRealtimeInfoOut.DriverLocation.Longitude,
			Latitude:  orderRealtimeInfoOut.DriverLocation.Latitude,
		}
	}

	return &v1.OrderRealtimeInfoRes{
		OriginAddress:        orderRealtimeInfoOut.OriginAddress,
		OriginLongitude:      orderRealtimeInfoOut.OriginLongitude,
		OriginLatitude:       orderRealtimeInfoOut.OriginLatitude,
		DestinationAddress:   orderRealtimeInfoOut.DestinationAddress,
		DestinationLongitude: orderRealtimeInfoOut.DestinationLongitude,
		DestinationLatitude:  orderRealtimeInfoOut.DestinationLatitude,
		TotalAmount:          orderRealtimeInfoOut.TotalAmount,
		Status:               orderRealtimeInfoOut.Status,
		DriverInfo:           driverInfo,
		DriverLocation:       driverLocation,
	}, nil
}
