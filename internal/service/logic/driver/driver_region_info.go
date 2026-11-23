package driver

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"

	"github.com/lowe21/lxv/pkg/errcode"
	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// RegionInfo 司机区域信息
//
// 参数:
//   - ctx: 上下文
//   - in.DriverID: 司机编号
//   - in.RegionID: 区域编号
//
// 返回:
//   - out.ID: 自增编号
//   - out.RegionID: 区域编号
//   - out.Version: 乐观锁版本号
//   - err: 错误
func (d *Driver) RegionInfo(ctx context.Context, in *dto.DriverRegionInfoIn) (out *dto.DriverRegionInfoOut, err error) {
	out, err = service.Driver().RegionInfoOrNil(ctx, in)
	if err != nil {
		return
	}
	if out == nil {
		err = errcode.New(errcode.ErrValidationFailed, "司机区域不存在")
	}

	return
}

// RegionInfoOrNil 司机区域信息，不存在则返回nil
//
// 参数:
//   - ctx: 上下文
//   - in.DriverID: 司机编号
//   - in.RegionID: 区域编号
//
// 返回:
//   - out.ID: 自增编号
//   - out.RegionID: 区域编号
//   - out.Version: 乐观锁版本号
//   - err: 错误
func (d *Driver) RegionInfoOrNil(ctx context.Context, in *dto.DriverRegionInfoIn) (out *dto.DriverRegionInfoOut, err error) {
	entity, err := model.FindOne[po.DriverRegion](ctx, dao.DriverRegion, model.WithUK(gdb.Map{
		dao.DriverRegion.DriverId: in.DriverID,
		dao.DriverRegion.RegionId: in.RegionID,
	}))
	if err != nil || entity == nil {
		return
	}

	return &dto.DriverRegionInfoOut{
		ID:       entity.Id,
		RegionID: entity.RegionId,
		Version:  entity.Version,
	}, nil
}
