package order

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service/dto"
)

// BillingInfo 订单计费信息
//
// 参数:
//   - ctx: 上下文
//   - in.OrderID: 订单编号
//
// 返回:
//   - out.DrivingMileage: 行驶里程；单位：米
//   - out.DrivingDuration: 行驶时长；单位：秒
//   - out.WaitingDuration: 等候时长；单位：秒
//   - out.RuleID: 规则编号
//   - out.RuleDetails: 规则明细
//   - out.DirectionPolicy: 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
//   - out.FeeDetails: 费用明细
//   - out.TotalAmount: 总金额；单位：元
//   - out.CreatedAt: 创建时间
//   - out.UpdatedAt: 更新时间
//   - out.Version: 乐观锁版本号
//   - err: 错误
func (*Order) BillingInfo(ctx context.Context, in *dto.OrderBillingInfoIn) (out *dto.OrderBillingInfoOut, err error) {
	key := constant.OrderBillingKey + ":" + in.OrderID

	value, err := g.Redis().Get(ctx, key)
	if err != nil {
		return
	}
	if !value.IsEmpty() {
		err = value.Scan(&out)
		return
	}

	orderBillingEntity, err := model.FindOne[po.OrderBilling](ctx, dao.OrderBilling, model.WithUK(gdb.Map{
		dao.OrderBilling.OrderId: in.OrderID,
	}))
	if err != nil {
		return
	}
	if orderBillingEntity == nil {
		out = &dto.OrderBillingInfoOut{}
		return
	}

	ruleDetails := make([]*dto.OrderBillingRuleItem, 0)
	if orderBillingEntity.RuleDetails != "" {
		if err = gjson.Unmarshal([]byte(orderBillingEntity.RuleDetails), &ruleDetails); err != nil {
			return
		}
	}

	feeDetails := make([]*dto.OrderBillingFeeItem, 0)
	if orderBillingEntity.FeeDetails != "" {
		if err = gjson.Unmarshal([]byte(orderBillingEntity.FeeDetails), &feeDetails); err != nil {
			return
		}
	}

	return &dto.OrderBillingInfoOut{
		DrivingMileage:  orderBillingEntity.DrivingMileage,
		DrivingDuration: orderBillingEntity.DrivingDuration,
		WaitingDuration: orderBillingEntity.WaitingDuration,
		RuleID:          orderBillingEntity.RuleId,
		RuleDetails:     ruleDetails,
		DirectionPolicy: orderBillingEntity.DirectionPolicy,
		FeeDetails:      feeDetails,
		TotalAmount:     orderBillingEntity.TotalAmount,
		CreatedAt:       orderBillingEntity.CreatedAt,
		UpdatedAt:       orderBillingEntity.UpdatedAt,
		Version:         orderBillingEntity.Version,
	}, nil
}
