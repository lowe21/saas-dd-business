package order

import (
	"context"

	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// CommissionInfoByAdmin 管理员订单抽成信息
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
//   - err: 错误
func (o *Order) CommissionInfoByAdmin(ctx context.Context, in *dto.OrderCommissionInfoByAdminIn) (out *dto.OrderCommissionInfoByAdminOut, err error) {
	orderCommissionInfoOut, err := service.Order().CommissionInfo(ctx, &dto.OrderCommissionInfoIn{
		OrderID: in.OrderID,
	})
	if err != nil {
		return
	}

	return &dto.OrderCommissionInfoByAdminOut{
		CommissionRatio:      orderCommissionInfoOut.CommissionRatio,
		CommissionFee:        orderCommissionInfoOut.CommissionFee,
		ExtraCommissionRatio: orderCommissionInfoOut.ExtraCommissionRatio,
		ExtraCommissionFee:   orderCommissionInfoOut.ExtraCommissionFee,
		CommissionAmount:     orderCommissionInfoOut.CommissionAmount,
	}, nil
}
