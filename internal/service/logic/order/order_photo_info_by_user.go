package order

import (
	"context"

	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// PhotoInfoByUser 订单照片信息
//
// 参数:
//   - ctx: 上下文
//   - in.UserID: 用户编号
//   - in.OrderID: 订单编号
//
// 返回:
//   - out.Before: 服务前
//   - out.After: 服务后
//   - err: 错误
func (o *Order) PhotoInfoByUser(ctx context.Context, in *dto.OrderPhotoInfoByUserIn) (out *dto.OrderPhotoInfoByUserOut, err error) {
	if _, err = service.Order().InfoByUser(ctx, &dto.OrderInfoByUserIn{
		UserID:  in.UserID,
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

	return &dto.OrderPhotoInfoByUserOut{
		Before: orderPhotoInfoOut.Before,
		After:  orderPhotoInfoOut.After,
	}, nil
}
