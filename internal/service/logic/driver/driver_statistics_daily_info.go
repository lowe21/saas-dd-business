package driver

import (
	"context"
	"math"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/gtime"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service/dto"
)

// StatisticsDailyInfo 司机每日统计信息
//
// 参数:
//   - ctx: 上下文
//   - in.DriverID: 司机编号
//   - in.Date: 日期
//
// 返回:
//   - out.Date: 日期
//   - out.OrderCount: 订单数
//   - out.IncomeAmount: 收入金额；单位：元
//   - out.OnlineDuration: 在线时长；单位：小时
//   - out.Version: 乐观锁版本号
//   - err: 错误
func (d *Driver) StatisticsDailyInfo(ctx context.Context, in *dto.DriverStatisticsDailyInfoIn) (out *dto.DriverStatisticsDailyInfoOut, err error) {
	date := in.Date
	if date == "" {
		date = gtime.Now().Format("Y-m-d")
	}

	driverStatisticsDailyEntity, err := model.FindOne[po.DriverStatisticsDaily](ctx, dao.DriverStatisticsDaily, model.WithUK(gdb.Map{
		dao.DriverStatisticsDaily.DriverId: in.DriverID,
		dao.DriverStatisticsDaily.Date:     date,
	}))
	if err != nil {
		return
	}
	if driverStatisticsDailyEntity == nil {
		out = &dto.DriverStatisticsDailyInfoOut{
			Date: date,
		}
		return
	}

	return &dto.DriverStatisticsDailyInfoOut{
		Date:           driverStatisticsDailyEntity.Date.Format("Y-m-d"),
		OrderCount:     driverStatisticsDailyEntity.OrderCount,
		IncomeAmount:   driverStatisticsDailyEntity.IncomeAmount,
		OnlineDuration: math.Round(float64(driverStatisticsDailyEntity.OnlineDuration)/360) / 10,
		Version:        driverStatisticsDailyEntity.Version,
	}, nil
}
