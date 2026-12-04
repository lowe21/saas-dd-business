package order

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

// Estimate 订单预估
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
func (o *Order) Estimate(ctx context.Context, in *dto.OrderEstimateIn) (out *dto.OrderEstimateOut, err error) {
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

	now := gtime.Now()

	orderModeDetailsOut, err := service.Order().ModeDetails(ctx, &dto.OrderModeDetailsIn{
		ModeID: regionLocationOut.ModeID,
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
		Policy:               orderModeDetailsOut.DirectionPolicy,
	})
	if err != nil {
		return
	}

	estimateID := util.Unique(now)
	estimateMileage := lbsDirectionDrivingOut.Distance
	estimateDuration := lbsDirectionDrivingOut.Duration
	estimateDetails := make([]*dto.OrderEstimateItem, 0)
	estimateAmount := 0.00

	ruleItem := orderModeDetailsOut.RuleItem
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

	if startingPrice > 0 {
		startingFee := &dto.OrderEstimateItem{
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
		estimateAmount = util.DecimalAdd(estimateAmount, startingPrice)
	}

	if mileage := util.DecimalSub(estimateMileage, startingPriceMileage); mileage > 0 {
		if mileageAmount := util.DecimalMul(ruleItem.MileagePrice, math.Ceil(mileage)); mileageAmount > 0 {
			estimateDetails = append(estimateDetails, &dto.OrderEstimateItem{
				FeeCode:     constant.FeeCodeMileageFee,
				FeeName:     "里程费",
				FeeDescribe: fmt.Sprintf("%s-%s %.2f元/公里，超出%.1f公里", ruleItem.StartTime, ruleItem.EndTime, ruleItem.MileagePrice, mileage),
				FeeAmount:   mileageAmount,
			})
			estimateAmount = util.DecimalAdd(estimateAmount, mileageAmount)
		}
	}

	if duration := estimateDuration - startingPriceDuration; duration > 0 {
		if durationAmount := util.DecimalMul(ruleItem.DurationPrice, float64(duration)); durationAmount > 0 {
			estimateDetails = append(estimateDetails, &dto.OrderEstimateItem{
				FeeCode:     constant.FeeCodeDurationFee,
				FeeName:     "时长费",
				FeeDescribe: fmt.Sprintf("%s-%s %.2f元/分钟，超出%d分钟", ruleItem.StartTime, ruleItem.EndTime, ruleItem.DurationPrice, duration),
				FeeAmount:   durationAmount,
			})
			estimateAmount = util.DecimalAdd(estimateAmount, durationAmount)
		}
	}

	if _, err = model.Insert[po.OrderEstimate](ctx, dao.OrderEstimate, &do.OrderEstimate{
		EstimateId:           estimateID,
		RegionId:             regionLocationOut.RegionID,
		OriginAddress:        in.OriginAddress,
		OriginLongitude:      in.OriginLongitude,
		OriginLatitude:       in.OriginLatitude,
		DestinationAddress:   in.DestinationAddress,
		DestinationLongitude: in.DestinationLongitude,
		DestinationLatitude:  in.DestinationLatitude,
		ModeId:               regionLocationOut.ModeID,
		RuleDetails:          orderModeDetailsOut.RuleDetails,
		DirectionPolicy:      orderModeDetailsOut.DirectionPolicy,
		EstimateMileage:      estimateMileage,
		EstimateDuration:     estimateDuration,
		EstimateDetails:      estimateDetails,
		EstimateAmount:       estimateAmount,
	}); err != nil {
		return
	}

	return &dto.OrderEstimateOut{
		EstimateID:       estimateID,
		EstimateMileage:  estimateMileage,
		EstimateDuration: estimateDuration,
		EstimateDetails:  estimateDetails,
		EstimateAmount:   estimateAmount,
	}, nil
}
