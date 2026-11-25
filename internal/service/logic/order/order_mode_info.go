package order

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/util/gconv"

	"github.com/lowe21/lxv/pkg/errcode"
	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// ModeInfo 订单模式信息
//
// 参数:
//   - ctx: 上下文
//   - in.ModeID: 模式编号
//
// 返回:
//   - out.RegionID: 区域编号
//   - out.ModeName: 模型名称
//   - out.RuleDetails: 规则明细
//   - out.DirectionPolicy: 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
//   - out.DispatchPolicy: 派单策略；SYSTEM=系统派单，MIXED=混合派单，GRAB=司机抢单
//   - out.IsDefault: 是否默认
//   - out.Status: 状态；true=启用，false=禁用
//   - out.Version: 乐观锁版本号
//   - err: 错误
func (o *Order) ModeInfo(ctx context.Context, in *dto.OrderModeInfoIn) (out *dto.OrderModeInfoOut, err error) {
	out, err = service.Order().ModeInfoOrNil(ctx, in)
	if err != nil {
		return
	}
	if out == nil {
		err = errcode.New(errcode.ErrValidationFailed, "订单模式不存在")
	}

	return
}

// ModeInfoOrNil 订单模式信息，不存在则返回nil
//
// 参数:
//   - ctx: 上下文
//   - in.ModeID: 模式编号
//
// 返回:
//   - out.RegionID: 区域编号
//   - out.ModeName: 模型名称
//   - out.RuleDetails: 规则明细
//   - out.DirectionPolicy: 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
//   - out.DispatchPolicy: 派单策略；SYSTEM=系统派单，MIXED=混合派单，GRAB=司机抢单
//   - out.IsDefault: 是否默认
//   - out.Status: 状态；true=启用，false=禁用
//   - out.Version: 乐观锁版本号
//   - err: 错误
func (o *Order) ModeInfoOrNil(ctx context.Context, in *dto.OrderModeInfoIn) (out *dto.OrderModeInfoOut, err error) {
	entity, err := model.FindOne[po.OrderMode](ctx, dao.OrderMode, model.WithUK(gdb.Map{
		dao.OrderMode.ModeId: in.ModeID,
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

	return &dto.OrderModeInfoOut{
		RegionID:        entity.RegionId,
		ModeName:        entity.ModeName,
		RuleDetails:     ruleDetails,
		DirectionPolicy: entity.DirectionPolicy,
		DispatchPolicy:  entity.DispatchPolicy,
		IsDefault:       gconv.Bool(entity.IsDefault),
		Status:          gconv.Bool(entity.Status),
		Version:         entity.Version,
	}, nil
}
