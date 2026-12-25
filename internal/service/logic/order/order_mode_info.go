package order

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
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
//   - out.ModeName: 模式名称
//   - out.RuleDetails: 规则明细
//   - out.ExtraCommissions: 额外抽成
//   - out.DirectionPolicy: 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
//   - out.DispatchPolicy: 派单策略；SYSTEM=系统派单，MIXED=混合派单，GRAB=抢单
//   - out.IsUploadAroundPhoto: 是否上传车辆四周照片
//   - out.IsUploadPlatePhoto: 是否上传车牌照片
//   - out.IsUploadVinPhoto: 是否上传车架号照片
//   - out.IsUploadDashboardPhoto: 是否上传仪表照片
//   - out.IsUploadInteriorPhoto: 是否上传内饰照片
//   - out.IsUploadTrunkPhoto: 是否上传后备箱照片
//   - out.IsDefault: 是否默认
//   - out.Status: 状态；true=启用，false=禁用
//   - out.Version: 版本
//   - err: 错误
func (o *Order) ModeInfo(ctx context.Context, in *dto.OrderModeInfoIn) (out *dto.OrderModeInfoOut, err error) {
	out, err = service.Order().ModeInfoOrNil(ctx, in)
	if err != nil {
		return
	}
	if out == nil {
		err = errcode.New(errcode.ErrNotFound, "订单模式不存在")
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
//   - out.ModeName: 模式名称
//   - out.RuleDetails: 规则明细
//   - out.ExtraCommissions: 额外抽成
//   - out.DirectionPolicy: 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
//   - out.DispatchPolicy: 派单策略；SYSTEM=系统派单，MIXED=混合派单，GRAB=抢单
//   - out.IsUploadAroundPhoto: 是否上传车辆四周照片
//   - out.IsUploadPlatePhoto: 是否上传车牌照片
//   - out.IsUploadVinPhoto: 是否上传车架号照片
//   - out.IsUploadDashboardPhoto: 是否上传仪表照片
//   - out.IsUploadInteriorPhoto: 是否上传内饰照片
//   - out.IsUploadTrunkPhoto: 是否上传后备箱照片
//   - out.IsDefault: 是否默认
//   - out.Status: 状态；true=启用，false=禁用
//   - out.Version: 版本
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
		if decErr := gjson.Unmarshal([]byte(entity.RuleDetails), &ruleDetails); decErr != nil {
			g.Log().Error(ctx, decErr)
		}
	}

	extraCommission := make([]*dto.OrderModeExtraCommission, 0)
	if entity.ExtraCommissions != "" {
		if decErr := gjson.Unmarshal([]byte(entity.ExtraCommissions), &extraCommission); decErr != nil {
			g.Log().Error(ctx, decErr)
		}
	}

	return &dto.OrderModeInfoOut{
		RegionID:               entity.RegionId,
		ModeName:               entity.ModeName,
		RuleDetails:            ruleDetails,
		ExtraCommissions:       extraCommission,
		DirectionPolicy:        entity.DirectionPolicy,
		DispatchPolicy:         entity.DispatchPolicy,
		IsUploadAroundPhoto:    gconv.Bool(entity.IsUploadAroundPhoto),
		IsUploadPlatePhoto:     gconv.Bool(entity.IsUploadPlatePhoto),
		IsUploadVinPhoto:       gconv.Bool(entity.IsUploadVinPhoto),
		IsUploadDashboardPhoto: gconv.Bool(entity.IsUploadDashboardPhoto),
		IsUploadInteriorPhoto:  gconv.Bool(entity.IsUploadInteriorPhoto),
		IsUploadTrunkPhoto:     gconv.Bool(entity.IsUploadTrunkPhoto),
		IsDefault:              gconv.Bool(entity.IsDefault),
		Status:                 gconv.Bool(entity.Status),
		Version:                entity.Version,
	}, nil
}
