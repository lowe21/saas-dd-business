package region

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/gtime"

	"github.com/lowe21/lxv/pkg/errcode"
	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/do"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service/dto"
	"saas-dd-business/util"
)

// Add 添加区域
//
// 参数:
//   - ctx: 上下文
//   - in.RegionCode: 区域编码
//   - in.RegionName: 区域名称
//   - in.RegionFence: 区域围栏
//   - in.Status: 状态；true=启用，false=禁用
//   - in.Sort: 排序
//
// 返回:
//   - out.RegionID: 区域编号
//   - err: 错误
func (r *Region) Add(ctx context.Context, in *dto.RegionAddIn) (out *dto.RegionAddOut, err error) {
	count, err := model.Count[po.Region](ctx, dao.Region)
	if err != nil {
		return
	}
	if count >= constant.RegionMaxCount {
		err = errcode.New(errcode.ErrValidationFailed, "区域数量已达上限")
		return
	}

	exists, err := model.Exist[po.Region](ctx, dao.Region, model.WithConditionOr(gdb.Map{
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

	now := gtime.Now()
	regionID := util.Unique(now)

	if _, err = model.Insert[po.Region](ctx, dao.Region, &do.Region{
		RegionId:    regionID,
		RegionCode:  in.RegionCode,
		RegionName:  in.RegionName,
		RegionFence: model.PolygonRaw(in.RegionFence),
		Status:      in.Status,
		Sort:        in.Sort,
		CreatedAt:   now,
	}, model.WithInvalidateUK(gdb.Map{
		dao.Region.RegionId: regionID,
	}), model.WithInvalidateUK(gdb.Map{
		dao.Region.RegionCode: in.RegionCode,
	})); err != nil {
		return
	}

	return &dto.RegionAddOut{
		RegionID: regionID,
	}, nil
}
