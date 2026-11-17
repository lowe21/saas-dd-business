package billing

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/encoding/gjson"

	"github.com/lowe21/lxv/pkg/errcode"
	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// EstimateInfo 计费预估信息
//
// 参数:
//   - ctx: 上下文
//   - in.EstimateID: 预估编号
//
// 返回:
//   - out.RegionID: 区域编号
//   - out.OriginAddress: 出发地
//   - out.OriginLongitude: 出发地经度
//   - out.OriginLatitude: 出发地纬度
//   - out.DestinationAddress: 目的地
//   - out.DestinationLongitude: 目的地经度
//   - out.DestinationLatitude: 目的地纬度
//   - out.BillingRuleID: 计费规则编号
//   - out.BillingRuleDetails: 计费规则明细
//   - out.DirectionPolicy: 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
//   - out.EstimateMileage: 预估里程；单位：公里
//   - out.EstimateDuration: 预估时长；单位：分钟
//   - out.EstimateDetails: 预估明细
//   - out.EstimateAmount: 预估金额；单位：元
//   - out.CreatedAt: 创建时间
//   - out.UpdatedAt: 更新时间
//   - out.Version: 乐观锁版本号
//   - err: 错误
func (b *Billing) EstimateInfo(ctx context.Context, in *dto.BillingEstimateInfoIn) (out *dto.BillingEstimateInfoOut, err error) {
	billingEstimateInfoOut, err := service.Billing().EstimateInfoOrNil(ctx, in)
	if err != nil {
		return
	}
	if billingEstimateInfoOut == nil {
		err = errcode.New(errcode.ErrValidationFailed, "计费预估不存在")
		return
	}

	return billingEstimateInfoOut, nil
}

// EstimateInfoOrNil 计费预估信息，不存在则返回nil
//
// 参数:
//   - ctx: 上下文
//   - in.EstimateID: 预估编号
//
// 返回:
//   - out.RegionID: 区域编号
//   - out.OriginAddress: 出发地
//   - out.OriginLongitude: 出发地经度
//   - out.OriginLatitude: 出发地纬度
//   - out.DestinationAddress: 目的地
//   - out.DestinationLongitude: 目的地经度
//   - out.DestinationLatitude: 目的地纬度
//   - out.BillingRuleID: 计费规则编号
//   - out.BillingRuleDetails: 计费规则明细
//   - out.DirectionPolicy: 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
//   - out.EstimateMileage: 预估里程；单位：公里
//   - out.EstimateDuration: 预估时长；单位：分钟
//   - out.EstimateDetails: 预估明细
//   - out.EstimateAmount: 预估金额；单位：元
//   - out.CreatedAt: 创建时间
//   - out.UpdatedAt: 更新时间
//   - out.Version: 乐观锁版本号
//   - err: 错误
func (b *Billing) EstimateInfoOrNil(ctx context.Context, in *dto.BillingEstimateInfoIn) (out *dto.BillingEstimateInfoOut, err error) {
	billingEstimateEntity, err := model.FindOne[po.BillingEstimate](ctx, dao.BillingEstimate, model.WithUK(gdb.Map{
		dao.BillingEstimate.EstimateId: in.EstimateID,
	}))
	if err != nil || billingEstimateEntity == nil {
		return
	}

	billingRuleDetails := make([]*dto.BillingRuleItem, 0)
	if billingEstimateEntity.BillingRuleDetails != "" {
		if err = gjson.Unmarshal([]byte(billingEstimateEntity.BillingRuleDetails), &billingRuleDetails); err != nil {
			return
		}
	}

	estimateDetails := make([]*dto.BillingEstimateItem, 0)
	if billingEstimateEntity.EstimateDetails != "" {
		if err = gjson.Unmarshal([]byte(billingEstimateEntity.EstimateDetails), &estimateDetails); err != nil {
			return
		}
	}

	return &dto.BillingEstimateInfoOut{
		RegionID:             billingEstimateEntity.RegionId,
		OriginAddress:        billingEstimateEntity.OriginAddress,
		OriginLongitude:      billingEstimateEntity.OriginLongitude,
		OriginLatitude:       billingEstimateEntity.OriginLatitude,
		DestinationAddress:   billingEstimateEntity.DestinationAddress,
		DestinationLongitude: billingEstimateEntity.DestinationLongitude,
		DestinationLatitude:  billingEstimateEntity.DestinationLatitude,
		BillingRuleID:        billingEstimateEntity.BillingRuleId,
		BillingRuleDetails:   billingRuleDetails,
		DirectionPolicy:      billingEstimateEntity.DirectionPolicy,
		EstimateMileage:      billingEstimateEntity.EstimateMileage,
		EstimateDuration:     billingEstimateEntity.EstimateDuration,
		EstimateDetails:      estimateDetails,
		EstimateAmount:       billingEstimateEntity.EstimateAmount,
		CreatedAt:            billingEstimateEntity.CreatedAt,
		UpdatedAt:            billingEstimateEntity.UpdatedAt,
		Version:              billingEstimateEntity.Version,
	}, nil
}
