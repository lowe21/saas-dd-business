package public

import (
	"context"

	"saas-dd-business/api/public/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) BillingEstimate(ctx context.Context, req *v1.BillingEstimateReq) (res *v1.BillingEstimateRes, err error) {
	billingEstimateOut, err := service.Billing().Estimate(ctx, &dto.BillingEstimateIn{
		OriginAddress:        req.OriginAddress,
		OriginLongitude:      req.OriginLongitude,
		OriginLatitude:       req.OriginLatitude,
		DestinationAddress:   req.DestinationAddress,
		DestinationLongitude: req.DestinationLongitude,
		DestinationLatitude:  req.DestinationLatitude,
	})
	if err != nil {
		return
	}

	estimateDetails := make([]*v1.BillingEstimateItem, len(billingEstimateOut.EstimateDetails))
	for index, estimateItem := range billingEstimateOut.EstimateDetails {
		estimateDetails[index] = &v1.BillingEstimateItem{
			FeeCode:     estimateItem.FeeCode,
			FeeName:     estimateItem.FeeName,
			FeeDescribe: estimateItem.FeeDescribe,
			FeeAmount:   estimateItem.FeeAmount,
		}
	}

	return &v1.BillingEstimateRes{
		EstimateID:       billingEstimateOut.EstimateID,
		EstimateMileage:  billingEstimateOut.EstimateMileage,
		EstimateDuration: billingEstimateOut.EstimateDuration,
		EstimateDetails:  estimateDetails,
		EstimateAmount:   billingEstimateOut.EstimateAmount,
	}, nil
}
