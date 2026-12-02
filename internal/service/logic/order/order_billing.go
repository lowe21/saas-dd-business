package order

import (
	"context"
	"fmt"
	"math"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/text/gstr"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
	"saas-dd-business/util"
)

// Billing 订单计费
//
// 参数:
//   - ctx: 上下文
//   - in.OrderID: 订单编号
//   - in.Now: 当前时间
//
// 返回:
//   - out.RuleDetails: 规则明细
//   - out.DirectionPolicy: 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
//   - out.DrivingMileage: 行驶里程；单位：米
//   - out.DrivingDuration: 行驶时长；单位：秒
//   - out.WaitingDuration: 等候时长；单位：秒
//   - out.FeeDetails: 费用明细
//   - out.TotalAmount: 总金额；单位：元
//   - err: 错误
func (o *Order) Billing(ctx context.Context, in *dto.OrderBillingIn) (out *dto.OrderBillingOut, err error) {
	defer func() {
		if err == nil && out == nil {
			out = &dto.OrderBillingOut{}
		}
	}()

	orderInfoOut, err := service.Order().Info(ctx, &dto.OrderInfoIn{
		OrderID: in.OrderID,
	})
	if err != nil || (orderInfoOut.Status != constant.OrderStatusWaiting && orderInfoOut.Status != constant.OrderStatusDriving && orderInfoOut.Status != constant.OrderStatusArrivedDestination) {
		return
	}

	orderBillingInfoOut, err := service.Order().BillingInfo(ctx, &dto.OrderBillingInfoIn{
		OrderID: in.OrderID,
	})
	if err != nil || len(orderBillingInfoOut.RuleDetails) == 0 {
		return
	}

	drivingMileage := orderBillingInfoOut.DrivingMileage
	drivingDuration := orderBillingInfoOut.DrivingDuration
	waitingDuration := orderBillingInfoOut.WaitingDuration
	feeDetails := make([]*dto.OrderBillingFeeItem, 0)
	totalAmount := 0.00

	if !orderInfoOut.WaitingAt.IsZero() {
		orderModeRuleItemOut, svcErr := service.Order().ModeRuleItem(ctx, &dto.OrderModeRuleItemIn{
			RuleDetails: orderBillingInfoOut.RuleDetails,
			Time:        orderInfoOut.CreatedAt.Format("H:i"),
		})
		if svcErr != nil {
			err = svcErr
			return
		}

		ruleItem := orderModeRuleItemOut.RuleItem
		drivingAt := orderInfoOut.DrivingAt
		if drivingAt.IsZero() {
			if drivingAt = in.Now; drivingAt == nil || drivingAt.IsZero() {
				drivingAt = gtime.Now()
			}
		}
		waitingDuration = max(int(drivingAt.Sub(orderInfoOut.WaitingAt).Seconds()), 0)

		if duration := int(math.Ceil(float64(waitingDuration)/60)) - ruleItem.FreeWaitingDuration; duration > 0 {
			if waitingAmount := util.DecimalMul(ruleItem.WaitingPrice, float64(duration)); waitingAmount > 0 {
				feeDetails = append(feeDetails, &dto.OrderBillingFeeItem{
					FeeCode:     constant.FeeCodeWaitingFee,
					FeeName:     "等候费",
					FeeDescribe: fmt.Sprintf("%s-%s %.2f元/分钟，超出%d分钟", ruleItem.StartTime, ruleItem.EndTime, ruleItem.WaitingPrice, duration),
					FeeAmount:   waitingAmount,
				})
				totalAmount = util.DecimalAdd(totalAmount, waitingAmount)
			}
		}
	}
	if !orderInfoOut.DrivingAt.IsZero() {
		orderModeRuleItemOut, svcErr := service.Order().ModeRuleItem(ctx, &dto.OrderModeRuleItemIn{
			RuleDetails: orderBillingInfoOut.RuleDetails,
			Time:        orderInfoOut.DrivingAt.Format("H:i"),
		})
		if svcErr != nil {
			err = svcErr
			return
		}

		ruleItem := orderModeRuleItemOut.RuleItem
		startingPrice := 0.00
		startingPriceMileage := 0.0
		startingPriceDuration := 0
		if orderInfoOut.IsInRegion {
			startingPrice = ruleItem.StartingPriceInRegion
			startingPriceMileage = ruleItem.StartingPriceInRegionMileage
			startingPriceDuration = ruleItem.StartingPriceInRegionDuration
		} else {
			startingPrice = ruleItem.StartingPriceOutRegion
			startingPriceMileage = ruleItem.StartingPriceOutRegionMileage
			startingPriceDuration = ruleItem.StartingPriceOutRegionDuration
		}

		if startingPrice > 0 {
			startingFee := &dto.OrderBillingFeeItem{
				FeeCode:     constant.FeeCodeStartingFee,
				FeeName:     "起步价",
				FeeDescribe: fmt.Sprintf("%s-%s %.2f元", ruleItem.StartTime, ruleItem.EndTime, startingPrice),
				FeeAmount:   startingPrice,
			}
			if orderInfoOut.IsInRegion {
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
			feeDetails = append(feeDetails, startingFee)
			totalAmount = util.DecimalAdd(totalAmount, startingPrice)
		}

		if mileage := util.DecimalSub(math.Ceil(float64(drivingMileage)/100)/10, startingPriceMileage); mileage > 0 {
			if mileageAmount := util.DecimalMul(ruleItem.MileagePrice, math.Ceil(mileage)); mileageAmount > 0 {
				feeDetails = append(feeDetails, &dto.OrderBillingFeeItem{
					FeeCode:     constant.FeeCodeMileageFee,
					FeeName:     "里程费",
					FeeDescribe: fmt.Sprintf("%s-%s %.2f元/公里，超出%.1f公里", ruleItem.StartTime, ruleItem.EndTime, ruleItem.MileagePrice, mileage),
					FeeAmount:   mileageAmount,
				})
				totalAmount = util.DecimalAdd(totalAmount, mileageAmount)
			}
		}

		if duration := int(math.Ceil(float64(drivingDuration)/60)) - startingPriceDuration; duration > 0 {
			if durationAmount := util.DecimalMul(ruleItem.DurationPrice, float64(duration)); durationAmount > 0 {
				feeDetails = append(feeDetails, &dto.OrderBillingFeeItem{
					FeeCode:     constant.FeeCodeDurationFee,
					FeeName:     "时长费",
					FeeDescribe: fmt.Sprintf("%s-%s %.2f元/分钟，超出%d分钟", ruleItem.StartTime, ruleItem.EndTime, ruleItem.DurationPrice, duration),
					FeeAmount:   durationAmount,
				})
				totalAmount = util.DecimalAdd(totalAmount, durationAmount)
			}
		}
	}

	orderBillingInfoOut.DrivingMileage = drivingMileage
	orderBillingInfoOut.DrivingDuration = drivingDuration
	orderBillingInfoOut.WaitingDuration = waitingDuration
	orderBillingInfoOut.FeeDetails = feeDetails
	orderBillingInfoOut.TotalAmount = totalAmount

	key := g.Server().GetName() + ":" + constant.OrderBillingKey + ":" + in.OrderID

	if _, err = g.Redis().Set(ctx, key, orderBillingInfoOut); err != nil {
		return
	}

	return &dto.OrderBillingOut{
		RuleDetails:     orderBillingInfoOut.RuleDetails,
		DirectionPolicy: orderBillingInfoOut.DirectionPolicy,
		DrivingMileage:  drivingMileage,
		DrivingDuration: drivingDuration,
		WaitingDuration: waitingDuration,
		FeeDetails:      feeDetails,
		TotalAmount:     totalAmount,
	}, nil
}
