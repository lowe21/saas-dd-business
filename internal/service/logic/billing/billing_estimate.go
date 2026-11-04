package billing

import (
	"context"
	"fmt"
	"math"

	"github.com/tidwall/geojson/geometry"

	"github.com/gogf/gf/v2/os/gtime"

	"github.com/lowe21/lxv/pkg/errcode"

	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// Estimate 计费预估
//
// 参数:
//   - ctx: 上下文
//   - in.OriginAddress: 出发地
//   - in.OriginLongitude: 出发地经度
//   - in.OriginLatitude: 出发地纬度
//   - in.DestinationAddress: 目的地
//   - in.DestinationLongitude: 目的地经度
//   - in.DestinationLatitude: 目的地纬度
//
// 返回:
//   - out.EstimateMileage: 预估里程；单位：公里
//   - out.EstimateDuration: 预估时长；单位：分钟
//   - out.EstimateDetails: 预估明细
//   - out.EstimateAmount: 预估金额
//   - err: 错误
func (b *Billing) Estimate(ctx context.Context, in *dto.BillingEstimateIn) (out *dto.BillingEstimateOut, err error) {
	regionLocationOut, err := service.Region().Location(ctx, &dto.RegionLocationIn{
		Longitude: in.OriginLongitude,
		Latitude:  in.OriginLatitude,
	})
	if err != nil {
		return
	}

	regionFenceOut, err := service.Region().Fence(ctx, &dto.RegionFenceIn{
		RegionID: regionLocationOut.RegionID,
	})
	if err != nil {
		return
	}

	billingRuleDetailOut, err := service.Billing().RuleDetailOrNil(ctx, &dto.BillingRuleDetailIn{
		BillingRuleID: regionLocationOut.BillingRuleID,
		BillingTime:   gtime.Now().Format("H:i"),
	})
	if err != nil {
		return
	}
	if billingRuleDetailOut == nil {
		err = errcode.New(errcode.ErrValidationFailed, "抱歉，当前区域暂未开通服务")
		return
	}

	lbsDirectionDrivingOut, err := service.LBS().DirectionDriving(ctx, &dto.LBSDirectionDrivingIn{
		OriginLongitude:      in.OriginLongitude,
		OriginLatitude:       in.OriginLatitude,
		DestinationLongitude: in.DestinationLongitude,
		DestinationLatitude:  in.DestinationLatitude,
		Policy:               billingRuleDetailOut.DirectionPolicy,
	})
	if err != nil {
		return
	}

	startingPrice := 0.00
	startingPriceIncludeMileage := 0.0
	startingPriceIncludeDuration := 0.0
	isInsideRegion := !regionFenceOut.Polygon.Empty() && regionFenceOut.Polygon.ContainsPoint(geometry.Point{
		X: in.OriginLongitude,
		Y: in.OriginLatitude,
	})
	if isInsideRegion {
		startingPrice = billingRuleDetailOut.StartingPriceInsideRegion
		startingPriceIncludeMileage = billingRuleDetailOut.StartingPriceInsideRegionIncludeMileage
		startingPriceIncludeDuration = billingRuleDetailOut.StartingPriceInsideRegionIncludeDuration
	} else {
		startingPrice = billingRuleDetailOut.StartingPriceOutsideRegion
		startingPriceIncludeMileage = billingRuleDetailOut.StartingPriceOutsideRegionIncludeMileage
		startingPriceIncludeDuration = billingRuleDetailOut.StartingPriceOutsideRegionIncludeDuration
	}
	mileagePrice := billingRuleDetailOut.MileagePrice
	durationPrice := billingRuleDetailOut.DurationPrice
	estimateMileage := lbsDirectionDrivingOut.Distance
	estimateDuration := lbsDirectionDrivingOut.Duration
	estimateDetail := make([]*dto.BillingEstimateDetail, 0)
	estimateAmount := startingPrice

	if startingPrice > 0 {
		startingFee := &dto.BillingEstimateDetail{
			FeeCode:     "STARTING_FEE",
			FeeName:     "起步价",
			FeeDescribe: fmt.Sprintf("%s-%s %.2f元", billingRuleDetailOut.StartTime, billingRuleDetailOut.EndTime, startingPrice),
			FeeAmount:   fmt.Sprintf("%.2f", startingPrice),
		}
		if isInsideRegion {
			startingFee.FeeDescribe = "区域内 " + startingFee.FeeDescribe
		} else {
			startingFee.FeeDescribe = "区域外 " + startingFee.FeeDescribe
		}
		if startingPriceIncludeMileage > 0 || startingPriceIncludeDuration > 0 {
			startingFee.FeeDescribe += "（含"
			if startingPriceIncludeMileage > 0 {
				startingFee.FeeDescribe += fmt.Sprintf(" %.1f公里", startingPriceIncludeMileage)
			}
			if startingPriceIncludeDuration > 0 {
				startingFee.FeeDescribe += fmt.Sprintf(" %.0f分钟", startingPriceIncludeDuration)
			}
			startingFee.FeeDescribe += "）"
		}
		estimateDetail = append(estimateDetail, startingFee)
	}

	if mileage := estimateMileage - startingPriceIncludeMileage; mileage > 0 {
		if mileageAmount := math.Ceil(mileage) * mileagePrice; mileageAmount > 0 {
			estimateDetail = append(estimateDetail, &dto.BillingEstimateDetail{
				FeeCode:     "MILEAGE_FEE",
				FeeName:     "里程费",
				FeeDescribe: fmt.Sprintf("超出%.1f公里", mileage),
				FeeAmount:   fmt.Sprintf("%.2f", mileageAmount),
			})
			estimateAmount += mileageAmount
		}
	}

	if duration := estimateDuration - startingPriceIncludeDuration; duration > 0 {
		if durationAmount := math.Ceil(duration) * durationPrice; durationAmount > 0 {
			estimateDetail = append(estimateDetail, &dto.BillingEstimateDetail{
				FeeCode:     "DURATION_FEE",
				FeeName:     "时长费",
				FeeDescribe: fmt.Sprintf("超出%.0f分钟", duration),
				FeeAmount:   fmt.Sprintf("%.2f", durationAmount),
			})
			estimateAmount += durationAmount
		}
	}

	return &dto.BillingEstimateOut{
		EstimateMileage:  estimateMileage,
		EstimateDuration: estimateDuration,
		EstimateDetails:  estimateDetail,
		EstimateAmount:   fmt.Sprintf("%.2f", estimateAmount),
	}, nil
}
