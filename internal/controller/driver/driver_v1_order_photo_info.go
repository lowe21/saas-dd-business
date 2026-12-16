package driver

import (
	"context"

	"saas-dd-business/api/driver/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) OrderPhotoInfo(ctx context.Context, req *v1.OrderPhotoInfoReq) (res *v1.OrderPhotoInfoRes, err error) {
	out, err := service.Order().PhotoInfoByDriver(ctx, &dto.OrderPhotoInfoByDriverIn{
		DriverID: req.IdentityID,
		OrderID:  req.OrderID,
	})
	if err != nil {
		return
	}

	before := (*v1.OrderPhotoInfo)(nil)
	if out.Before != nil {
		before = &v1.OrderPhotoInfo{
			FrontPhoto:     out.Before.FrontPhoto,
			BackPhoto:      out.Before.BackPhoto,
			LeftPhoto:      out.Before.LeftPhoto,
			RightPhoto:     out.Before.RightPhoto,
			PlatePhoto:     out.Before.PlatePhoto,
			VinPhoto:       out.Before.VinPhoto,
			DashboardPhoto: out.Before.DashboardPhoto,
			InteriorPhoto:  out.Before.InteriorPhoto,
			TrunkPhoto:     out.Before.TrunkPhoto,
		}
	}

	after := (*v1.OrderPhotoInfo)(nil)
	if out.After != nil {
		after = &v1.OrderPhotoInfo{
			FrontPhoto:     out.After.FrontPhoto,
			BackPhoto:      out.After.BackPhoto,
			LeftPhoto:      out.After.LeftPhoto,
			RightPhoto:     out.After.RightPhoto,
			PlatePhoto:     out.After.PlatePhoto,
			VinPhoto:       out.After.VinPhoto,
			DashboardPhoto: out.After.DashboardPhoto,
			InteriorPhoto:  out.After.InteriorPhoto,
			TrunkPhoto:     out.After.TrunkPhoto,
		}
	}

	return &v1.OrderPhotoInfoRes{
		Before: before,
		After:  after,
	}, nil
}
