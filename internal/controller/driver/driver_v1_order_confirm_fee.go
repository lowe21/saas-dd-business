package driver

import (
	"context"

	"saas-dd-business/api/driver/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) OrderConfirmFee(ctx context.Context, req *v1.OrderConfirmFeeReq) (res *v1.OrderConfirmFeeRes, err error) {
	if _, err = service.Order().ConfirmFeeByDriver(ctx, &dto.OrderConfirmFeeByDriverIn{
		DriverID:       req.IdentityID,
		OrderID:        req.OrderID,
		FrontPhoto:     req.FrontPhoto,
		BackPhoto:      req.BackPhoto,
		LeftPhoto:      req.LeftPhoto,
		RightPhoto:     req.RightPhoto,
		PlatePhoto:     req.PlatePhoto,
		VinPhoto:       req.VinPhoto,
		DashboardPhoto: req.DashboardPhoto,
		InteriorPhoto:  req.InteriorPhoto,
		TrunkPhoto:     req.TrunkPhoto,
		OtherFee:       req.OtherFee,
		FeeDescribe:    req.FeeDescribe,
		PaymentMethod:  req.PaymentMethod,
	}); err != nil {
		return
	}

	return &v1.OrderConfirmFeeRes{}, nil
}
