package user

import (
	"context"

	"saas-dd-business/api/user/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) OrderRealtime(ctx context.Context, req *v1.OrderRealtimeReq) (res *v1.OrderRealtimeRes, err error) {
	orderRealtimeOut, err := service.Order().RealTimeByUser(ctx, &dto.OrderRealtimeByUserIn{
		UserID:  req.IdentityID,
		OrderID: req.OrderID,
	})
	if err != nil {
		return
	}

	driverInfo := (*v1.OrderDriverInfo)(nil)
	if orderRealtimeOut.DriverInfo != nil {
		driverInfo = &v1.OrderDriverInfo{
			DriverID:     orderRealtimeOut.DriverInfo.DriverID,
			PhoneNumber:  orderRealtimeOut.DriverInfo.PhoneNumber,
			Name:         orderRealtimeOut.DriverInfo.Name,
			Rate:         orderRealtimeOut.DriverInfo.Rate,
			ServiceCount: orderRealtimeOut.DriverInfo.ServiceCount,
		}
	}

	driverLocation := (*v1.OrderDriverLocation)(nil)
	if orderRealtimeOut.DriverLocation != nil {
		driverLocation = &v1.OrderDriverLocation{
			Longitude: orderRealtimeOut.DriverLocation.Longitude,
			Latitude:  orderRealtimeOut.DriverLocation.Latitude,
		}
	}

	return &v1.OrderRealtimeRes{
		OriginAddress:        orderRealtimeOut.OriginAddress,
		OriginLongitude:      orderRealtimeOut.OriginLongitude,
		OriginLatitude:       orderRealtimeOut.OriginLatitude,
		DestinationAddress:   orderRealtimeOut.DestinationAddress,
		DestinationLongitude: orderRealtimeOut.DestinationLongitude,
		DestinationLatitude:  orderRealtimeOut.DestinationLatitude,
		TotalAmount:          orderRealtimeOut.TotalAmount,
		Status:               orderRealtimeOut.Status,
		DriverInfo:           driverInfo,
		DriverLocation:       driverLocation,
	}, nil
}
