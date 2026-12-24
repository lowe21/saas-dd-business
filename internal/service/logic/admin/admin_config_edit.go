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

// ConfigEdit 编辑配置
//
// 参数:
//   - ctx: 上下文
//   - in.RegionID: 区域编号
//   - in.Region: 区域
//   - in.OrderMode: 订单模式
//   - in.DriverEmploymentList: 司机用工列表
//
// 返回:
//   - out: 无
//   - err: 错误
func (a *Admin) ConfigEdit(ctx context.Context, in *dto.AdminConfigEditIn) (out *dto.AdminConfigEditOut, err error) {
	regionInfoOut, err := service.Region().Info(ctx, &dto.RegionInfoIn{
		RegionID: in.RegionID,
	})
	if err != nil {
		return
	}

	if _, err = service.Admin().CheckConfig(ctx, &dto.AdminCheckConfigIn{
		RegionID:             in.RegionID,
		Region:               in.Region,
		OrderMode:            in.OrderMode,
		DriverEmploymentList: in.DriverEmploymentList,
	}); err != nil {
		return
	}

	orderModeInfoOut, err := service.Order().ModeInfoOrNil(ctx, &dto.OrderModeInfoIn{
		ModeID: regionInfoOut.ModeID,
	})
	if err != nil {
		return
	}

	driverEmploymentListOut, err := service.Driver().EmploymentList(ctx, &dto.DriverEmploymentListIn{
		RegionID: in.RegionID,
	})
	if err != nil {
		return
	}

	if err = model.Transaction[po.Region](ctx, dao.Region, func(ctx context.Context, _ gdb.TX) (err error) {
		now := gtime.Now()
		modeID := regionInfoOut.ModeID
		if orderModeInfoOut == nil || orderModeInfoOut.RegionID != in.RegionID {
			modeID = util.Unique(now)
		}

		if err = model.UpdateOneOrFail[po.Region](ctx, dao.Region, &do.Region{
			RegionCode:  in.Region.RegionCode,
			RegionName:  in.Region.RegionName,
			RegionFence: model.PolygonRaw(in.Region.RegionFence.Coordinates),
			ModeId:      modeID,
			Status:      in.Region.Status,
			Sort:        in.Region.Sort,
			Version:     model.Increment(dao.Region.Version, 1),
		}, model.WithUK(gdb.Map{
			dao.Region.RegionId: in.RegionID,
		}), model.WithInvalidateUK(gdb.Map{
			dao.Region.RegionCode: in.Region.RegionCode,
		}), model.WithInvalidateUK(gdb.Map{
			dao.Region.RegionCode: regionInfoOut.RegionCode,
		}), model.WithCondition(gdb.Map{
			dao.Region.Version: regionInfoOut.Version,
		})); err != nil {
			return
		}

		if orderModeInfoOut != nil && orderModeInfoOut.RegionID == in.RegionID {
			if err = model.UpdateOneOrFail[po.OrderMode](ctx, dao.OrderMode, &do.OrderMode{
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
				Status:                 in.OrderMode.Status,
				Version:                model.Increment(dao.OrderMode.Version, 1),
			}, model.WithUK(gdb.Map{
				dao.OrderMode.ModeId: modeID,
			}), model.WithCondition(gdb.Map{
				dao.OrderMode.RegionId: orderModeInfoOut.RegionID,
				dao.OrderMode.Version:  orderModeInfoOut.Version,
			})); err != nil {
				return
			}
		} else {
			if _, err = model.Insert[po.OrderMode](ctx, dao.OrderMode, &do.OrderMode{
				ModeId:                 modeID,
				RegionId:               in.RegionID,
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
		}

		driverEmploymentMap := make(map[string]*dto.DriverEmploymentItem, len(driverEmploymentListOut.List))
		for _, item := range driverEmploymentListOut.List {
			driverEmploymentMap[item.EmploymentType] = item
		}

		for _, driverEmploymentItem := range in.DriverEmploymentList {
			if item, ok := driverEmploymentMap[driverEmploymentItem.EmploymentType]; ok {
				if err = model.UpdateOneOrFail[po.DriverEmployment](ctx, dao.DriverEmployment, &do.DriverEmployment{
					MonthlyFee:      driverEmploymentItem.MonthlyFee,
					CommissionRatio: driverEmploymentItem.CommissionRatio,
					CommissionFee:   driverEmploymentItem.CommissionFee,
					Status:          driverEmploymentItem.Status,
					Version:         model.Increment(dao.DriverEmployment.Version, 1),
				}, model.WithUK(gdb.Map{
					dao.DriverEmployment.EmploymentId: item.EmploymentID,
				}), model.WithCondition(gdb.Map{
					dao.DriverEmployment.RegionId: in.RegionID,
					dao.DriverEmployment.Version:  item.Version,
				})); err != nil {
					return
				}
			} else {
				employmentID := util.Unique(now)

				if _, err = model.Insert[po.DriverEmployment](ctx, dao.DriverEmployment, &do.DriverEmployment{
					EmploymentId:    employmentID,
					RegionId:        in.RegionID,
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
		}
		return
	}); err != nil {
		return
	}

	return &dto.AdminConfigEditOut{}, nil
}
