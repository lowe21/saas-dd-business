package order

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service/dto"
)

// CommissionInfo 订单抽成信息
//
// 参数:
//   - ctx: 上下文
//   - in.OrderID: 订单编号
//
// 返回:
//   - out.CommissionRatio: 抽成比例；单位：百分比/单
//   - out.CommissionFee: 抽成费用；单位：元/单
//   - out.ExtraCommissionRatio: 额外抽成比例；单位：百分比/单
//   - out.ExtraCommissionFee: 额外抽成费用；单位：元/单
//   - out.CommissionAmount: 抽成金额；单位：元
//   - out.Version: 版本
//   - err: 错误
func (o *Order) CommissionInfo(ctx context.Context, in *dto.OrderCommissionInfoIn) (out *dto.OrderCommissionInfoOut, err error) {
	defer func() {
		if err == nil && out == nil {
			out = &dto.OrderCommissionInfoOut{}
		}
	}()

	entity, err := model.FindOne[po.OrderCommission](ctx, dao.OrderCommission, model.WithUK(gdb.Map{
		dao.OrderCommission.OrderId: in.OrderID,
	}))
	if err != nil || entity == nil {
		return
	}

	return &dto.OrderCommissionInfoOut{
		CommissionRatio:      entity.CommissionRatio,
		CommissionFee:        entity.CommissionFee,
		ExtraCommissionRatio: entity.ExtraCommissionRatio,
		ExtraCommissionFee:   entity.ExtraCommissionFee,
		CommissionAmount:     entity.CommissionAmount,
		Version:              entity.Version,
	}, nil
}
