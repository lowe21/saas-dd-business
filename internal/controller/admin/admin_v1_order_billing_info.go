package admin

import (
	"context"

	"saas-dd-business/api/admin/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) OrderBillingInfo(ctx context.Context, req *v1.OrderBillingInfoReq) (res *v1.OrderBillingInfoRes, err error) {
	out, err := service.Order().BillingInfoByAdmin(ctx, &dto.OrderBillingInfoByAdminIn{
		OrderID: req.OrderID,
	})
	if err != nil {
		return
	}

	feeDetails := make([]*v1.OrderBillingFeeItem, len(out.FeeDetails))
	for i, feeItem := range out.FeeDetails {
		feeDetails[i] = &v1.OrderBillingFeeItem{
			FeeCode:     feeItem.FeeCode,
			FeeName:     feeItem.FeeName,
			FeeDescribe: feeItem.FeeDescribe,
			FeeAmount:   feeItem.FeeAmount,
		}
	}

	return &v1.OrderBillingInfoRes{
		DrivingMileage:  out.DrivingMileage,
		DrivingDuration: out.DrivingDuration,
		WaitingDuration: out.WaitingDuration,
		FeeDetails:      feeDetails,
		TotalAmount:     out.TotalAmount,
		Status:          out.Status,
	}, nil
}
