package user

import (
	"context"

	"saas-dd-business/api/user/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) OrderCancelInfo(ctx context.Context, req *v1.OrderCancelInfoReq) (res *v1.OrderCancelInfoRes, err error) {
	out, err := service.Order().CancelInfoByUser(ctx, &dto.OrderCancelInfoByUserIn{
		UserID:  req.IdentityID,
		OrderID: req.OrderID,
	})
	if err != nil {
		return
	}

	feeDetails := make([]*v1.OrderCancelInfoFeeItem, len(out.FeeDetails))
	for i, feeItem := range out.FeeDetails {
		feeDetails[i] = &v1.OrderCancelInfoFeeItem{
			FeeCode:     feeItem.FeeCode,
			FeeName:     feeItem.FeeName,
			FeeDescribe: feeItem.FeeDescribe,
			FeeAmount:   feeItem.FeeAmount,
		}
	}

	return &v1.OrderCancelInfoRes{
		CancelCountLeft: out.CancelCountLeft,
		FeeDetails:      feeDetails,
		TotalAmount:     out.TotalAmount,
	}, nil
}
