package admin

import (
	"context"

	"saas-dd-business/api/admin/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) OrderCommissionInfo(ctx context.Context, req *v1.OrderCommissionInfoReq) (res *v1.OrderCommissionInfoRes, err error) {
	out, err := service.Order().CommissionInfoByAdmin(ctx, &dto.OrderCommissionInfoByAdminIn{
		OrderID: req.OrderID,
	})
	if err != nil {
		return
	}

	return &v1.OrderCommissionInfoRes{
		CommissionRatio:      out.CommissionRatio,
		CommissionFee:        out.CommissionFee,
		ExtraCommissionRatio: out.ExtraCommissionRatio,
		ExtraCommissionFee:   out.ExtraCommissionFee,
		CommissionAmount:     out.CommissionAmount,
	}, nil
}
