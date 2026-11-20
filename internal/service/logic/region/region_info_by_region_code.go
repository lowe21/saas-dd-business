package region

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/util/gconv"

	"github.com/lowe21/lxv/pkg/errcode"
	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// InfoByRegionCode 区域信息
//
// 参数:
//   - ctx: 上下文
//   - in.RegionCode: 区域编码
//
// 返回:
//   - out.RegionID: 区域编号
//   - out.RegionName: 区域名称
//   - out.RegionFence: 区域围栏
//   - out.RuleID: 规则编号
//   - out.Status: 状态；true=启用，false=禁用
//   - out.Sort: 排序
//   - out.Version: 乐观锁版本号
//   - err: 错误
func (r *Region) InfoByRegionCode(ctx context.Context, in *dto.RegionInfoByRegionCodeIn) (out *dto.RegionInfoByRegionCodeOut, err error) {
	out, err = service.Region().InfoByRegionCodeOrNil(ctx, in)
	if err != nil {
		return
	}
	if out == nil {
		err = errcode.New(errcode.ErrValidationFailed, "区域不存在")
	}

	return
}

// InfoByRegionCodeOrNil 区域信息，不存在则返回nil
//
// 参数:
//   - ctx: 上下文
//   - in.RegionCode: 区域编码
//
// 返回:
//   - out.RegionID: 区域编号
//   - out.RegionName: 区域名称
//   - out.RegionFence: 区域围栏
//   - out.RuleID: 规则编号
//   - out.Status: 状态；true=启用，false=禁用
//   - out.Sort: 排序
//   - out.Version: 乐观锁版本号
//   - err: 错误
func (r *Region) InfoByRegionCodeOrNil(ctx context.Context, in *dto.RegionInfoByRegionCodeIn) (out *dto.RegionInfoByRegionCodeOut, err error) {
	entity, err := model.FindOne[po.Region](ctx, dao.Region, model.WithUK(gdb.Map{
		dao.Region.RegionCode: in.RegionCode,
	}))
	if err != nil || entity == nil {
		return
	}

	return &dto.RegionInfoByRegionCodeOut{
		RegionID:    entity.RegionId,
		RegionName:  entity.RegionName,
		RegionFence: entity.RegionFence,
		RuleID:      entity.RuleId,
		Status:      gconv.Bool(entity.Status),
		Sort:        entity.Sort,
		Version:     entity.Version,
	}, nil
}
