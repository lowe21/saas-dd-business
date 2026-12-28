package order

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/encoding/gjson"

	"github.com/lowe21/lxv/pkg/model"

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
//   - out.RuleDetails: 规则明细
//   - out.DirectionPolicy: 导航路线策略；DEFAULT=默认，SHORT_DISTANCE=距离最短，LEAST_DURATION=时间最少
//   - out.DrivingMileage: 行驶里程；单位：米
//   - out.DrivingDuration: 行驶时长；单位：秒
//   - out.WaitingDuration: 等候时长；单位：秒
//   - out.FeeDetails: 费用明细
//   - out.TotalAmount: 总金额；单位：元
//   - out.Status: 状态；NOT_STARTED=未计费，IN_PROGRESS=计费中，FINISHED=计费结束
//   - out.Version: 版本
//   - err: 错误
func (*Order) BillingInfo(ctx context.Context, in *dto.OrderBillingInfoIn) (out *dto.OrderBillingInfoOut, err error) {
	defer func() {
		if err == nil && out == nil {
			out = &dto.OrderBillingInfoOut{}
		}
	}()

	entity, err := model.FindOne[po.OrderBilling](ctx, dao.OrderBilling, model.WithUK(gdb.Map{
		dao.OrderBilling.OrderId: in.OrderID,
	}))
	if err != nil || entity == nil {
		return
	}

	ruleDetails := make([]*dto.OrderBillingRuleItem, 0)
	if entity.RuleDetails != "" {
		if err = gjson.Unmarshal([]byte(entity.RuleDetails), &ruleDetails); err != nil {
			return
		}
	}

	feeDetails := make([]*dto.OrderBillingFeeItem, 0)
	if entity.FeeDetails != "" {
		if err = gjson.Unmarshal([]byte(entity.FeeDetails), &feeDetails); err != nil {
			return
		}
	}

	return &dto.OrderBillingInfoOut{
		RuleDetails:     ruleDetails,
		DirectionPolicy: entity.DirectionPolicy,
		DrivingMileage:  entity.DrivingMileage,
		DrivingDuration: entity.DrivingDuration,
		WaitingDuration: entity.WaitingDuration,
		FeeDetails:      feeDetails,
		TotalAmount:     entity.TotalAmount,
		Status:          entity.Status,
		Version:         entity.Version,
	}, nil
}
