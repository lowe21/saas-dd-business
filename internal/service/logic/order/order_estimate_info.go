package order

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

// EstimateInfo 订单预估信息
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
//   - out.ModeID: 模式编号
//   - out.RuleDetails: 规则明细
//   - out.DirectionPolicy: 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
//   - out.EstimateMileage: 预估里程；单位：公里
//   - out.EstimateDuration: 预估时长；单位：分钟
//   - out.EstimateDetails: 预估明细
//   - out.EstimateAmount: 预估金额；单位：元
//   - out.CreatedAt: 创建时间
//   - out.Version: 乐观锁版本号
//   - err: 错误
func (o *Order) EstimateInfo(ctx context.Context, in *dto.OrderEstimateInfoIn) (out *dto.OrderEstimateInfoOut, err error) {
	out, err = service.Order().EstimateInfoOrNil(ctx, in)
	if err != nil {
		return
	}
	if out == nil {
		err = errcode.New(errcode.ErrValidationFailed, "订单预估不存在")
	}

	return
}

// EstimateInfoOrNil 订单预估信息，不存在则返回nil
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
//   - out.ModeID: 模式编号
//   - out.RuleDetails: 规则明细
//   - out.DirectionPolicy: 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
//   - out.EstimateMileage: 预估里程；单位：公里
//   - out.EstimateDuration: 预估时长；单位：分钟
//   - out.EstimateDetails: 预估明细
//   - out.EstimateAmount: 预估金额；单位：元
//   - out.CreatedAt: 创建时间
//   - out.Version: 乐观锁版本号
//   - err: 错误
func (o *Order) EstimateInfoOrNil(ctx context.Context, in *dto.OrderEstimateInfoIn) (out *dto.OrderEstimateInfoOut, err error) {
	entity, err := model.FindOne[po.OrderEstimate](ctx, dao.OrderEstimate, model.WithUK(gdb.Map{
		dao.OrderEstimate.EstimateId: in.EstimateID,
	}))
	if err != nil || entity == nil {
		return
	}

	ruleDetails := make([]*dto.OrderModeRuleItem, 0)
	if entity.RuleDetails != "" {
		if err = gjson.Unmarshal([]byte(entity.RuleDetails), &ruleDetails); err != nil {
			return
		}
	}

	estimateDetails := make([]*dto.OrderEstimateItem, 0)
	if entity.EstimateDetails != "" {
		if err = gjson.Unmarshal([]byte(entity.EstimateDetails), &estimateDetails); err != nil {
			return
		}
	}

	return &dto.OrderEstimateInfoOut{
		RegionID:             entity.RegionId,
		OriginAddress:        entity.OriginAddress,
		OriginLongitude:      entity.OriginLongitude,
		OriginLatitude:       entity.OriginLatitude,
		DestinationAddress:   entity.DestinationAddress,
		DestinationLongitude: entity.DestinationLongitude,
		DestinationLatitude:  entity.DestinationLatitude,
		ModeID:               entity.ModeId,
		RuleDetails:          ruleDetails,
		DirectionPolicy:      entity.DirectionPolicy,
		EstimateMileage:      entity.EstimateMileage,
		EstimateDuration:     entity.EstimateDuration,
		EstimateDetails:      estimateDetails,
		EstimateAmount:       entity.EstimateAmount,
		CreatedAt:            entity.CreatedAt,
		Version:              entity.Version,
	}, nil
}
