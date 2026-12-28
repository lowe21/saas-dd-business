package order

import (
	"context"

	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// PhotoInfoByAdmin 订单照片信息
//
// 参数:
//   - ctx: 上下文
//   - in.OrderID: 订单编号
//
// 返回:
//   - out.Before: 服务前
//   - out.After: 服务后
//   - err: 错误
func (o *Order) PhotoInfoByAdmin(ctx context.Context, in *dto.OrderPhotoInfoByAdminIn) (out *dto.OrderPhotoInfoByAdminOut, err error) {
	if _, err = service.Order().Info(ctx, &dto.OrderInfoIn{
		OrderID: in.OrderID,
	}); err != nil {
		return
	}

	orderPhotoInfoOut, err := service.Order().PhotoInfo(ctx, &dto.OrderPhotoInfoIn{
		OrderID: in.OrderID,
	})
	if err != nil {
		return
	}

	return &dto.OrderPhotoInfoByAdminOut{
		Before: orderPhotoInfoOut.Before,
		After:  orderPhotoInfoOut.After,
	}, nil
}
