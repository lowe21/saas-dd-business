package order

import (
	"context"
	"fmt"
	"math"

	"github.com/gogf/gf/v2/text/gstr"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
	"saas-dd-business/util"
)

// BillingCalculate 订单计费计算
//
// 参数:
//   - ctx: 上下文
//   - in.OrderID: 订单编号
//   - in.DrivingMileage: 行驶里程；单位：米
//   - in.Now: 当前时间
//
// 返回:
//   - out.DrivingMileage: 行驶里程；单位：米
//   - out.DrivingDuration: 行驶时长；单位：秒
//   - out.WaitingDuration: 等候时长；单位：秒
//   - out.FeeDetails: 费用明细
//   - out.TotalAmount: 总金额；单位：元
//   - out.Version: 版本
//   - err: 错误
func (o *Order) BillingCalculate(ctx context.Context, in *dto.OrderBillingCalculateIn) (out *dto.OrderBillingCalculateOut, err error) {
	defer func() {
		if err == nil && out == nil {
			out = &dto.OrderBillingCalculateOut{}
		}
	}()

	orderInfoOut, err := service.Order().InfoOrNil(ctx, &dto.OrderInfoIn{
		OrderID: in.OrderID,
	})
	if err != nil || orderInfoOut == nil {
		return
	}

	orderBillingInfoOut, err := service.Order().BillingInfo(ctx, &dto.OrderBillingInfoIn{
		OrderID: in.OrderID,
	})
	if err != nil {
		return
	}

	drivingMileage := orderBillingInfoOut.DrivingMileage
	if in.DrivingMileage > 0 {
		drivingMileage = in.DrivingMileage
	}
	drivingDuration := orderBillingInfoOut.DrivingDuration
	waitingDuration := orderBillingInfoOut.WaitingDuration
	feeDetails := make([]*dto.OrderBillingFeeItem, 0)
	totalAmount := 0.00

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
			feeName := "起步价"
			if orderInfoOut.IsInRegion {
				feeName = "区域内" + feeName
			} else {
				feeName = "区域外" + feeName
			}

			feeDescribe := fmt.Sprintf("%s-%s %.2f元", ruleItem.StartTime, ruleItem.EndTime, startingPrice)
			if startingPriceMileage > 0 || startingPriceDuration > 0 {
				items := make([]string, 0)
				if startingPriceMileage > 0 {
					items = append(items, fmt.Sprintf("%.1f公里", startingPriceMileage))
				}
				if startingPriceDuration > 0 {
					items = append(items, fmt.Sprintf("%d分钟", startingPriceDuration))
				}
				if len(items) > 0 {
					feeDescribe += "，含" + gstr.Join(items, "、")
				}
			}

			feeDetails = append(feeDetails, &dto.OrderBillingFeeItem{
				FeeCode:     constant.FeeCodeStartingFee,
				FeeName:     feeName,
				FeeDescribe: feeDescribe,
				FeeAmount:   startingPrice,
			})
			totalAmount = util.DecimalAdd(totalAmount, startingPrice)
		}

		if mileage := util.DecimalSub(math.Ceil(drivingMileage/100)/10, startingPriceMileage); mileage > 0 {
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

		if !orderInfoOut.ArrivedDestinationAt.IsZero() {
			drivingDuration = max(int(orderInfoOut.ArrivedDestinationAt.Sub(orderInfoOut.DrivingAt).Seconds()), 0)
		} else {
			drivingDuration = max(int(in.Now.Sub(orderInfoOut.DrivingAt).Seconds()), 0)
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
		if !orderInfoOut.DrivingAt.IsZero() {
			waitingDuration = max(int(orderInfoOut.DrivingAt.Sub(orderInfoOut.WaitingAt).Seconds()), 0)
		} else {
			waitingDuration = max(int(in.Now.Sub(orderInfoOut.WaitingAt).Seconds()), 0)
		}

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

	return &dto.OrderBillingCalculateOut{
		DrivingMileage:  drivingMileage,
		DrivingDuration: drivingDuration,
		WaitingDuration: waitingDuration,
		FeeDetails:      feeDetails,
		TotalAmount:     totalAmount,
		Version:         orderBillingInfoOut.Version,
	}, nil
}
