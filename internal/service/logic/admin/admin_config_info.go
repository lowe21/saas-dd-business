package admin

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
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
//   - out.OrderMode: 订单模式
//   - out.DriverEmployments: 司机用工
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
		if decodeErr := gjson.Unmarshal([]byte(regionInfoOut.RegionFence), regionFence); decodeErr != nil {
			g.Log().Error(ctx, decodeErr)
		}
	}

	orderModeInfoOut, err := service.Order().ModeInfoOrNil(ctx, &dto.OrderModeInfoIn{
		ModeID: regionInfoOut.ModeID,
	})
	if err != nil {
		return
	}

	orderMode := &dto.AdminConfigOrderMode{}
	if orderModeInfoOut != nil {
		if err = gconv.Scan(orderModeInfoOut, orderMode); err != nil {
			return
		}
	}

	entities, err := model.FindAll[po.DriverEmployment](ctx, dao.DriverEmployment, model.WithCondition(gdb.Map{
		dao.DriverEmployment.RegionId: in.RegionID,
	}))
	if err != nil {
		return
	}

	driverEmployments := make([]*dto.AdminConfigDriverEmployment, len(entities))
	for i, entity := range entities {
		driverEmployments[i] = &dto.AdminConfigDriverEmployment{
			EmploymentType:  entity.EmploymentType,
			MonthlyFee:      entity.MonthlyFee,
			CommissionRatio: entity.CommissionRatio,
			CommissionFee:   entity.CommissionFee,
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
		OrderMode:         orderMode,
		DriverEmployments: driverEmployments,
	}, nil
}
