package billing

import (
	"context"
	"fmt"
	"math"

	"github.com/tidwall/geojson/geometry"

	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/text/gstr"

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
//   - out.EstimateAmount: 预估金额；单位：元
//   - err: 错误
func (b *Billing) Estimate(ctx context.Context, in *dto.BillingEstimateIn) (out *dto.BillingEstimateOut, err error) {
	now := gtime.Now()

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
		Time:   now.Format("H:i"),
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
	startingPriceMileage := 0.0
	startingPriceDuration := 0
	isInRegion := !regionFenceOut.Polygon.Empty() && regionFenceOut.Polygon.ContainsPoint(geometry.Point{
		X: in.OriginLongitude,
		Y: in.OriginLatitude,
	})
	if isInRegion {
		startingPrice = ruleItem.StartingPriceInRegion
		startingPriceMileage = ruleItem.StartingPriceInRegionMileage
		startingPriceDuration = ruleItem.StartingPriceInRegionDuration
	} else {
		startingPrice = ruleItem.StartingPriceOutRegion
		startingPriceMileage = ruleItem.StartingPriceOutRegionMileage
		startingPriceDuration = ruleItem.StartingPriceOutRegionDuration
	}
	mileagePrice := ruleItem.MileagePrice
	durationPrice := ruleItem.DurationPrice
	estimateID := util.Unique(now)
	estimateMileage := lbsDirectionDrivingOut.Distance
	estimateDuration := lbsDirectionDrivingOut.Duration
	estimateDetails := make([]*dto.BillingEstimateItem, 0)
	estimateAmount := startingPrice

	if startingPrice > 0 {
		startingFee := &dto.BillingEstimateItem{
			FeeCode:     constant.FeeCodeStartingFee,
			FeeName:     "起步价",
			FeeDescribe: fmt.Sprintf("%s-%s %.2f元", ruleItem.StartTime, ruleItem.EndTime, startingPrice),
			FeeAmount:   startingPrice,
		}
		if isInRegion {
			startingFee.FeeName = "区域内" + startingFee.FeeName
		} else {
			startingFee.FeeName = "区域外" + startingFee.FeeName
		}
		if startingPriceMileage > 0 || startingPriceDuration > 0 {
			includes := make([]string, 0)
			if startingPriceMileage > 0 {
				includes = append(includes, fmt.Sprintf("%.1f公里", startingPriceMileage))
			}
			if startingPriceDuration > 0 {
				includes = append(includes, fmt.Sprintf("%d分钟", startingPriceDuration))
			}
			if len(includes) > 0 {
				startingFee.FeeDescribe += "，含" + gstr.Join(includes, "和")
			}
		}
		estimateDetails = append(estimateDetails, startingFee)
	}

	if mileage := util.DecimalSub(estimateMileage, startingPriceMileage); mileage > 0 {
		if mileageAmount := util.DecimalMul(mileagePrice, math.Ceil(mileage)); mileageAmount > 0 {
			estimateDetails = append(estimateDetails, &dto.BillingEstimateItem{
				FeeCode:     constant.FeeCodeMileageFee,
				FeeName:     "里程费",
				FeeDescribe: fmt.Sprintf("%s-%s %.2f元/公里，超出%.1f公里", ruleItem.StartTime, ruleItem.EndTime, mileagePrice, mileage),
				FeeAmount:   mileageAmount,
			})
			estimateAmount = util.DecimalAdd(estimateAmount, mileageAmount)
		}
	}

	if duration := estimateDuration - startingPriceDuration; duration > 0 {
		if durationAmount := util.DecimalMul(durationPrice, float64(duration)); durationAmount > 0 {
			estimateDetails = append(estimateDetails, &dto.BillingEstimateItem{
				FeeCode:     constant.FeeCodeDurationFee,
				FeeName:     "时长费",
				FeeDescribe: fmt.Sprintf("%s-%s %.2f元/分钟，超出%d分钟", ruleItem.StartTime, ruleItem.EndTime, durationPrice, duration),
				FeeAmount:   durationAmount,
			})
			estimateAmount = util.DecimalAdd(estimateAmount, durationAmount)
		}
	}

	if _, err = model.Insert[po.BillingEstimate](ctx, dao.BillingEstimate, &do.BillingEstimate{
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
		EstimateAmount:   estimateAmount,
	}, nil
}
