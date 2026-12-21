package region

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/gtime"

	"github.com/lowe21/lxv/pkg/errcode"
	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/do"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// Edit 编辑区域
//
// 参数:
//   - ctx: 上下文
//   - in.RegionID: 区域编号
//   - in.RegionCode: 区域编码
//   - in.RegionName: 区域名称
//   - in.RegionFence: 区域围栏
//   - in.Status: 状态；true=启用，false=禁用
//   - in.Sort: 排序
//
// 返回:
//   - out: 无
//   - err: 错误
func (r *Region) Edit(ctx context.Context, in *dto.RegionEditIn) (out *dto.RegionEditOut, err error) {
	regionInfoOut, err := service.Region().Info(ctx, &dto.RegionInfoIn{
		RegionID: in.RegionID,
	})
	if err != nil {
		return
	}

	exists, err := model.Exist[po.Region](ctx, dao.Region, model.WithCondition(gdb.Map{
		model.WhereNotEqual(dao.Region.RegionId): in.RegionID,
	}), model.WithConditionOr(gdb.Map{
		dao.Region.RegionCode: in.RegionCode,
		dao.Region.RegionName: in.RegionName,
	}))
	if err != nil {
		return
	}
	if exists {
		err = errcode.New(errcode.ErrValidationFailed, "区域编码或名称已存在")
		return
	}

	if err = model.UpdateOneOrFail[po.Region](ctx, dao.Region, &do.Region{
		RegionCode:  in.RegionCode,
		RegionName:  in.RegionName,
		RegionFence: model.PolygonRaw(in.RegionFence),
		Status:      in.Status,
		Sort:        in.Sort,
		UpdatedAt:   gtime.Now(),
		Version:     model.Increment(dao.Region.Version, 1),
	}, model.WithUK(gdb.Map{
		dao.Region.RegionId: in.RegionID,
	}), model.WithInvalidateUK(gdb.Map{
		dao.Region.RegionCode: in.RegionCode,
	}), model.WithInvalidateUK(gdb.Map{
		dao.Region.RegionCode: regionInfoOut.RegionCode,
	}), model.WithCondition(gdb.Map{
		dao.Region.Version: regionInfoOut.Version,
	})); err != nil {
		return
	}

	return &dto.RegionEditOut{}, nil
}
