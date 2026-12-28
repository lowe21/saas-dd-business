package admin

import (
	"context"

	"saas-dd-business/api/admin/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) OrderEstimateInfo(ctx context.Context, req *v1.OrderEstimateInfoReq) (res *v1.OrderEstimateInfoRes, err error) {
	out, err := service.Order().EstimateInfoByAdmin(ctx, &dto.OrderEstimateInfoByAdminIn{
		EstimateID: req.EstimateID,
	})
	if err != nil {
		return
	}

	estimateDetails := make([]*v1.OrderEstimateItem, len(out.EstimateDetails))
	for i, estimateItem := range out.EstimateDetails {
		estimateDetails[i] = &v1.OrderEstimateItem{
			FeeCode:     estimateItem.FeeCode,
			FeeName:     estimateItem.FeeName,
			FeeDescribe: estimateItem.FeeDescribe,
			FeeAmount:   estimateItem.FeeAmount,
		}
	}

	return &v1.OrderEstimateInfoRes{
		EstimateMileage:  out.EstimateMileage,
		EstimateDuration: out.EstimateDuration,
		EstimateDetails:  estimateDetails,
		EstimateAmount:   out.EstimateAmount,
	}, nil
}
