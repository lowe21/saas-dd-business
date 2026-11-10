package user

import (
	"context"

	"saas-dd-business/api/user/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) OrderCancel(ctx context.Context, req *v1.OrderCancelReq) (res *v1.OrderCancelRes, err error) {
	orderCancelOut, err := service.Order().CancelByUser(ctx, &dto.OrderCancelByUserIn{
		UserID:       req.IdentityID,
		OrderID:      req.OrderID,
		CancelReason: req.CancelReason,
	})
	if err != nil {
		return
	}

	feeDetails := make([]*v1.OrderCancelFeeItem, len(orderCancelOut.FeeDetails))
	for index, feeItem := range orderCancelOut.FeeDetails {
		feeDetails[index] = &v1.OrderCancelFeeItem{
			FeeCode:     feeItem.FeeCode,
			FeeName:     feeItem.FeeName,
			FeeDescribe: feeItem.FeeDescribe,
			FeeAmount:   feeItem.FeeAmount,
		}
	}

	return &v1.OrderCancelRes{
		CancelCount: orderCancelOut.CancelCount,
		FeeDetails:  feeDetails,
		TotalAmount: orderCancelOut.TotalAmount,
	}, nil
}
