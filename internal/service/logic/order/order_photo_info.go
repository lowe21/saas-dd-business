package order

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service/dto"
)

// PhotoInfo 订单照片信息
//
// 参数:
//   - ctx: 上下文
//   - in.OrderID: 订单编号
//
// 返回:
//   - out.Before: 服务前
//   - out.After: 服务后
//   - err: 错误
func (o *Order) PhotoInfo(ctx context.Context, in *dto.OrderPhotoInfoIn) (out *dto.OrderPhotoInfoOut, err error) {
	defer func() {
		if err == nil && out == nil {
			out = &dto.OrderPhotoInfoOut{}
		}
	}()

	entity, err := model.FindOne[po.OrderPhoto](ctx, dao.OrderPhoto, model.WithUK(gdb.Map{
		dao.OrderPhoto.OrderId: in.OrderID,
	}))
	if err != nil || entity == nil {
		return
	}

	before := (*dto.OrderPhotoInfo)(nil)
	if entity.BeforeFrontPhoto != "" || entity.BeforeBackPhoto != "" || entity.BeforeLeftPhoto != "" || entity.BeforeRightPhoto != "" || entity.BeforePlatePhoto != "" || entity.BeforeVinPhoto != "" || entity.BeforeDashboardPhoto != "" || entity.BeforeInteriorPhoto != "" || entity.BeforeTrunkPhoto != "" {
		before = &dto.OrderPhotoInfo{
			FrontPhoto:     entity.BeforeFrontPhoto,
			BackPhoto:      entity.BeforeBackPhoto,
			LeftPhoto:      entity.BeforeLeftPhoto,
			RightPhoto:     entity.BeforeRightPhoto,
			PlatePhoto:     entity.BeforePlatePhoto,
			VinPhoto:       entity.BeforeVinPhoto,
			DashboardPhoto: entity.BeforeDashboardPhoto,
			InteriorPhoto:  entity.BeforeInteriorPhoto,
			TrunkPhoto:     entity.BeforeTrunkPhoto,
		}
	}

	after := (*dto.OrderPhotoInfo)(nil)
	if entity.AfterFrontPhoto != "" || entity.AfterBackPhoto != "" || entity.AfterLeftPhoto != "" || entity.AfterRightPhoto != "" || entity.AfterPlatePhoto != "" || entity.AfterVinPhoto != "" || entity.AfterDashboardPhoto != "" || entity.AfterInteriorPhoto != "" || entity.AfterTrunkPhoto != "" {
		after = &dto.OrderPhotoInfo{
			FrontPhoto:     entity.AfterFrontPhoto,
			BackPhoto:      entity.AfterBackPhoto,
			LeftPhoto:      entity.AfterLeftPhoto,
			RightPhoto:     entity.AfterRightPhoto,
			PlatePhoto:     entity.AfterPlatePhoto,
			VinPhoto:       entity.AfterVinPhoto,
			DashboardPhoto: entity.AfterDashboardPhoto,
			InteriorPhoto:  entity.AfterInteriorPhoto,
			TrunkPhoto:     entity.AfterTrunkPhoto,
		}
	}

	return &dto.OrderPhotoInfoOut{
		Before: before,
		After:  after,
	}, nil
}
