package admin

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"

	"github.com/lowe21/lxv/pkg/errcode"
	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/do"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// ConfigEdit 编辑配置
//
// 参数:
//   - ctx: 上下文
//   - in.RegionID: 区域编号
//   - in.Region: 区域
//   - in.OrderMode: 订单模式
//   - in.DriverEmployments: 司机用工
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

	exist, err := model.Exist[po.Region](ctx, dao.Region, model.WithCondition(gdb.Map{
		model.WhereNotEqual(dao.Region.RegionId): in.RegionID,
	}), model.WithConditionOr(gdb.Map{
		dao.Region.RegionCode: in.Region.RegionCode,
		dao.Region.RegionName: in.Region.RegionName,
	}))
	if err != nil {
		return
	}
	if exist {
		err = errcode.New(errcode.ErrValidationFailed, "区域编码或名称已存在")
		return
	}

	if _, err = service.Admin().CheckConfig(ctx, &dto.AdminCheckConfigIn{
		Region:            in.Region,
		OrderMode:         in.OrderMode,
		DriverEmployments: in.DriverEmployments,
	}); err != nil {
		return
	}

	if err = model.Transaction[po.Region](ctx, dao.Region, func(ctx context.Context, _ gdb.TX) (err error) {
		if err = model.UpdateOneOrFail[po.Region](ctx, dao.Region, &do.Region{
			RegionCode:  in.Region.RegionCode,
			RegionName:  in.Region.RegionName,
			RegionFence: model.PolygonRaw(in.Region.RegionFence.Coordinates),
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
			Version:                model.Increment(dao.OrderMode.Version, 1),
		}, model.WithUK(gdb.Map{
			dao.OrderMode.ModeId: regionInfoOut.ModeID,
		}), model.WithCondition(gdb.Map{
			dao.OrderMode.RegionId: in.RegionID,
		})); err != nil {
			return
		}

		entities, err := model.FindAll[po.DriverEmployment](ctx, dao.DriverEmployment, model.WithCondition(gdb.Map{
			dao.DriverEmployment.RegionId: in.RegionID,
		}))
		if err != nil {
			return
		}

		entitiesMap := make(map[string]*po.DriverEmployment, len(entities))
		for _, entity := range entities {
			entitiesMap[entity.EmploymentType] = entity
		}

		for _, driverEmployment := range in.DriverEmployments {
			entity, ok := entitiesMap[driverEmployment.EmploymentType]
			if !ok {
				return errcode.New(errcode.ErrValidationFailed, "司机用工类型不完整")
			}

			if err = model.UpdateOneOrFail[po.DriverEmployment](ctx, dao.DriverEmployment, &do.DriverEmployment{
				MonthlyFee:      driverEmployment.MonthlyFee,
				CommissionRatio: driverEmployment.CommissionRatio,
				CommissionFee:   driverEmployment.CommissionFee,
				Version:         model.Increment(dao.DriverEmployment.Version, 1),
			}, model.WithUK(gdb.Map{
				dao.DriverEmployment.EmploymentId: entity.EmploymentId,
			}), model.WithCondition(gdb.Map{
				dao.DriverEmployment.RegionId: in.RegionID,
			})); err != nil {
				return
			}
		}
		return
	}); err != nil {
		return
	}

	return &dto.AdminConfigEditOut{}, nil
}
