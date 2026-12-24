package admin

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/gtime"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/do"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
	"saas-dd-business/util"
)

// ConfigAdd 添加配置
//
// 参数:
//   - ctx: 上下文
//   - in.Region: 区域
//   - in.OrderMode: 订单模式
//   - in.DriverEmploymentList: 司机用工列表
//
// 返回:
//   - out.RegionID: 区域编号
//   - err: 错误
func (a *Admin) ConfigAdd(ctx context.Context, in *dto.AdminConfigAddIn) (out *dto.AdminConfigAddOut, err error) {
	if _, err = service.Admin().CheckConfig(ctx, &dto.AdminCheckConfigIn{
		Region:               in.Region,
		OrderMode:            in.OrderMode,
		DriverEmploymentList: in.DriverEmploymentList,
	}); err != nil {
		return
	}

	now := gtime.Now()
	regionID := util.Unique(now)

	if err = model.Transaction[po.Region](ctx, dao.Region, func(ctx context.Context, _ gdb.TX) (err error) {
		modeID := util.Unique(now)

		if _, err = model.Insert[po.Region](ctx, dao.Region, &do.Region{
			RegionId:    regionID,
			RegionCode:  in.Region.RegionCode,
			RegionName:  in.Region.RegionName,
			RegionFence: model.PolygonRaw(in.Region.RegionFence.Coordinates),
			ModeId:      modeID,
			Status:      in.Region.Status,
			Sort:        in.Region.Sort,
			CreatedAt:   now,
		}, model.WithInvalidateUK(gdb.Map{
			dao.Region.RegionId: regionID,
		}), model.WithInvalidateUK(gdb.Map{
			dao.Region.RegionCode: in.Region.RegionCode,
		})); err != nil {
			return
		}

		if _, err = model.Insert[po.OrderMode](ctx, dao.OrderMode, &do.OrderMode{
			ModeId:                 modeID,
			RegionId:               regionID,
			ModeName:               in.OrderMode.ModeName,
			RuleDetails:            in.OrderMode.RuleDetails,
			DirectionPolicy:        in.OrderMode.DirectionPolicy,
			DispatchPolicy:         in.OrderMode.DispatchPolicy,
			IsUploadAroundPhoto:    in.OrderMode.IsUploadAroundPhoto,
			IsUploadPlatePhoto:     in.OrderMode.IsUploadPlatePhoto,
			IsUploadVinPhoto:       in.OrderMode.IsUploadVinPhoto,
			IsUploadDashboardPhoto: in.OrderMode.IsUploadDashboardPhoto,
			IsUploadInteriorPhoto:  in.OrderMode.IsUploadInteriorPhoto,
			IsUploadTrunkPhoto:     in.OrderMode.IsUploadTrunkPhoto,
			IsDefault:              true,
			Status:                 in.OrderMode.Status,
			CreatedAt:              now,
		}, model.WithInvalidateUK(gdb.Map{
			dao.OrderMode.ModeId: modeID,
		})); err != nil {
			return
		}

		for _, driverEmploymentItem := range in.DriverEmploymentList {
			employmentID := util.Unique(now)

			if _, err = model.Insert[po.DriverEmployment](ctx, dao.DriverEmployment, &do.DriverEmployment{
				EmploymentId:    employmentID,
				RegionId:        regionID,
				EmploymentType:  driverEmploymentItem.EmploymentType,
				MonthlyFee:      driverEmploymentItem.MonthlyFee,
				CommissionRatio: driverEmploymentItem.CommissionRatio,
				CommissionFee:   driverEmploymentItem.CommissionFee,
				Status:          driverEmploymentItem.Status,
				CreatedAt:       now,
			}, model.WithInvalidateUK(gdb.Map{
				dao.DriverEmployment.EmploymentId: employmentID,
			})); err != nil {
				return
			}
		}
		return
	}); err != nil {
		return
	}

	return &dto.AdminConfigAddOut{
		RegionID: regionID,
	}, nil
}
