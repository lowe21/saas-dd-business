package order

import (
	"context"

	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// EstimateInfoByAdmin 管理员订单预估信息
//
// 参数:
//   - ctx: 上下文
//   - in.EstimateID: 预估编号
//
// 返回:
//   - out.EstimateMileage: 预估里程；单位：公里
//   - out.EstimateDuration: 预估时长；单位：分钟
//   - out.EstimateDetails: 预估明细
//   - out.EstimateAmount: 预估金额；单位：元
//   - err: 错误
func (o *Order) EstimateInfoByAdmin(ctx context.Context, in *dto.OrderEstimateInfoByAdminIn) (out *dto.OrderEstimateInfoByAdminOut, err error) {
	orderEstimateInfoOut, err := service.Order().EstimateInfo(ctx, &dto.OrderEstimateInfoIn{
		EstimateID: in.EstimateID,
	})
	if err != nil {
		return
	}

	return &dto.OrderEstimateInfoByAdminOut{
		EstimateMileage:  orderEstimateInfoOut.EstimateMileage,
		EstimateDuration: orderEstimateInfoOut.EstimateDuration,
		EstimateDetails:  orderEstimateInfoOut.EstimateDetails,
		EstimateAmount:   orderEstimateInfoOut.EstimateAmount,
	}, nil
}
