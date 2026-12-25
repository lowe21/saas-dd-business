package admin

import (
	"context"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"

	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// ConfigInfo 配置信息
//
// 参数:
//   - ctx: 上下文
//   - in.RegionID: 区域编号
//
// 返回:
//   - out.Region: 区域
//   - out.DriverEmployments: 司机用工
//   - out.OrderMode: 订单模式
//   - err: 错误
func (a *Admin) ConfigInfo(ctx context.Context, in *dto.AdminConfigInfoIn) (out *dto.AdminConfigInfoOut, err error) {
	regionInfoOut, err := service.Region().Info(ctx, &dto.RegionInfoIn{
		RegionID: in.RegionID,
	})
	if err != nil {
		return
	}

	regionFence := &dto.AdminConfigRegionFence{}
	if regionInfoOut.RegionFence != "" {
		if decErr := gjson.Unmarshal([]byte(regionInfoOut.RegionFence), regionFence); decErr != nil {
			g.Log().Error(ctx, decErr)
		}
	}

	driverEmploymentListOut, err := service.Driver().EmploymentList(ctx, &dto.DriverEmploymentListIn{
		RegionID: in.RegionID,
	})
	if err != nil {
		return
	}

	driverEmployments := make([]*dto.AdminConfigDriverEmployment, len(driverEmploymentListOut.List))
	for i, item := range driverEmploymentListOut.List {
		driverEmployments[i] = &dto.AdminConfigDriverEmployment{
			EmploymentType:  item.EmploymentType,
			MonthlyFee:      item.MonthlyFee,
			CommissionRatio: item.CommissionRatio,
			CommissionFee:   item.CommissionFee,
			Status:          item.Status,
		}
	}

	orderModeInfoOut, err := service.Order().ModeInfoOrNil(ctx, &dto.OrderModeInfoIn{
		ModeID: regionInfoOut.ModeID,
	})
	if err != nil {
		return
	}

	orderMode := &dto.AdminConfigOrderMode{}
	if orderModeInfoOut != nil && orderModeInfoOut.RegionID == in.RegionID {
		if err = gconv.Scan(orderModeInfoOut, orderMode); err != nil {
			return
		}
	}

	return &dto.AdminConfigInfoOut{
		Region: &dto.AdminConfigRegion{
			RegionCode:  regionInfoOut.RegionCode,
			RegionName:  regionInfoOut.RegionName,
			RegionFence: regionFence,
			Status:      regionInfoOut.Status,
			Sort:        regionInfoOut.Sort,
		},
		DriverEmployments: driverEmployments,
		OrderMode:         orderMode,
	}, nil
}
