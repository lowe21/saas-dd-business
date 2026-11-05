package billing

import (
	"context"
	"fmt"
	"math"

	"github.com/tidwall/geojson/geometry"

	"github.com/gogf/gf/v2/os/gtime"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/do"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
	"saas-dd-business/util"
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
//   - out.EstimateID: 预估编号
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

	billingRuleDetailsOut, err := service.Billing().RuleDetails(ctx, &dto.BillingRuleDetailsIn{
		RuleID: regionLocationOut.RuleID,
		Time:   gtime.Now().Format("H:i"),
	})
	if err != nil {
		return
	}

	lbsDirectionDrivingOut, err := service.LBS().DirectionDriving(ctx, &dto.LBSDirectionDrivingIn{
		OriginLongitude:      in.OriginLongitude,
		OriginLatitude:       in.OriginLatitude,
		DestinationLongitude: in.DestinationLongitude,
		DestinationLatitude:  in.DestinationLatitude,
		Policy:               billingRuleDetailsOut.DirectionPolicy,
	})
	if err != nil {
		return
	}

	ruleItem := billingRuleDetailsOut.RuleItem
	startingPrice := 0.00
	startingPriceIncludeMileage := 0.0
	startingPriceIncludeDuration := 0.0
	isInsideRegion := !regionFenceOut.Polygon.Empty() && regionFenceOut.Polygon.ContainsPoint(geometry.Point{
		X: in.OriginLongitude,
		Y: in.OriginLatitude,
	})
	if isInsideRegion {
		startingPrice = ruleItem.StartingPriceInsideRegion
		startingPriceIncludeMileage = ruleItem.StartingPriceInsideRegionIncludeMileage
		startingPriceIncludeDuration = ruleItem.StartingPriceInsideRegionIncludeDuration
	} else {
		startingPrice = ruleItem.StartingPriceOutsideRegion
		startingPriceIncludeMileage = ruleItem.StartingPriceOutsideRegionIncludeMileage
		startingPriceIncludeDuration = ruleItem.StartingPriceOutsideRegionIncludeDuration
	}
	mileagePrice := ruleItem.MileagePrice
	durationPrice := ruleItem.DurationPrice
	estimateID := util.Unique()
	estimateMileage := lbsDirectionDrivingOut.Distance
	estimateDuration := lbsDirectionDrivingOut.Duration
	estimateDetails := make([]*dto.BillingEstimateItem, 0)
	estimateAmount := startingPrice

	if startingPrice > 0 {
		startingFee := &dto.BillingEstimateItem{
			FeeCode:     constant.FeeCodeStartingFee,
			FeeName:     "起步价",
			FeeDescribe: fmt.Sprintf("%s-%s %.2f元", ruleItem.StartTime, ruleItem.EndTime, startingPrice),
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
		estimateDetails = append(estimateDetails, startingFee)
	}

	if mileage := estimateMileage - startingPriceIncludeMileage; mileage > 0 {
		if mileageAmount := math.Ceil(mileage) * mileagePrice; mileageAmount > 0 {
			estimateDetails = append(estimateDetails, &dto.BillingEstimateItem{
				FeeCode:     constant.FeeCodeMileageFee,
				FeeName:     "里程费",
				FeeDescribe: fmt.Sprintf("超出%.1f公里", mileage),
				FeeAmount:   fmt.Sprintf("%.2f", mileageAmount),
			})
			estimateAmount += mileageAmount
		}
	}

	if duration := estimateDuration - startingPriceIncludeDuration; duration > 0 {
		if durationAmount := math.Ceil(duration) * durationPrice; durationAmount > 0 {
			estimateDetails = append(estimateDetails, &dto.BillingEstimateItem{
				FeeCode:     constant.FeeCodeDurationFee,
				FeeName:     "时长费",
				FeeDescribe: fmt.Sprintf("超出%.0f分钟", duration),
				FeeAmount:   fmt.Sprintf("%.2f", durationAmount),
			})
			estimateAmount += durationAmount
		}
	}

	if _, err = model.InsertOne[po.BillingEstimate](ctx, dao.BillingEstimate, &do.BillingEstimate{
		EstimateId:           estimateID,
		RegionId:             regionLocationOut.RegionID,
		OriginAddress:        in.OriginAddress,
		OriginLongitude:      in.OriginLongitude,
		OriginLatitude:       in.OriginLatitude,
		DestinationAddress:   in.DestinationAddress,
		DestinationLongitude: in.DestinationLongitude,
		DestinationLatitude:  in.DestinationLatitude,
		BillingRuleId:        regionLocationOut.RuleID,
		BillingRuleDetails:   billingRuleDetailsOut.RuleDetails,
		DirectionPolicy:      billingRuleDetailsOut.DirectionPolicy,
		EstimateMileage:      estimateMileage,
		EstimateDuration:     estimateDuration,
		EstimateDetails:      estimateDetails,
		EstimateAmount:       estimateAmount,
	}); err != nil {
		return
	}

	return &dto.BillingEstimateOut{
		EstimateID:       estimateID,
		EstimateMileage:  estimateMileage,
		EstimateDuration: estimateDuration,
		EstimateDetails:  estimateDetails,
		EstimateAmount:   fmt.Sprintf("%.2f", estimateAmount),
	}, nil
}
