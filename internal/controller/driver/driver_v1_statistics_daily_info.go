package driver

import (
	"context"

	"saas-dd-business/api/driver/v1"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func (c *ControllerV1) StatisticsDailyInfo(ctx context.Context, req *v1.StatisticsDailyInfoReq) (res *v1.StatisticsDailyInfoRes, err error) {
	driverStatisticsDailyInfoOut, err := service.Driver().StatisticsDailyInfo(ctx, &dto.DriverStatisticsDailyInfoIn{
		DriverID: req.IdentityID,
		Date:     req.Date,
	})
	if err != nil {
		return
	}

	return &v1.StatisticsDailyInfoRes{
		Date:           driverStatisticsDailyInfoOut.Date,
		OrderCount:     driverStatisticsDailyInfoOut.OrderCount,
		IncomeAmount:   driverStatisticsDailyInfoOut.IncomeAmount,
		OnlineDuration: driverStatisticsDailyInfoOut.OnlineDuration,
	}, nil
}
