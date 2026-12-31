package admin

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service/dto"
)

// ConfigList 配置列表
//
// 参数:
//   - ctx: 上下文
//   - in.PageNo: 页码
//   - in.PageSize: 每页条数
//
// 返回:
//   - out.List: 列表
//   - out.TotalCount: 总数
//   - err: 错误
func (a *Admin) ConfigList(ctx context.Context, in *dto.AdminConfigListIn) (out *dto.AdminConfigListOut, err error) {
	entities, totalCount, err := model.FindList[po.Region](ctx, dao.Region, model.WithFields(
		dao.Region.RegionId, dao.Region.RegionName, dao.Region.Status, dao.Region.Sort, dao.Region.CreatedAt,
	), model.WithOrder(
		dao.Region.Sort, model.Asc,
	), model.WithOrder(
		dao.Region.CreatedAt, model.Asc,
	), model.WithOrder(
		dao.Region.Id, model.Asc,
	), model.WithPage(in.PageNo), model.WithLimit(in.PageSize))
	if err != nil {
		return
	}

	list := make([]*dto.AdminConfigItem, len(entities))
	for i, entity := range entities {
		list[i] = &dto.AdminConfigItem{
			RegionID:   entity.RegionId,
			RegionName: entity.RegionName,
			Status:     gconv.Bool(entity.Status),
			Sort:       entity.Sort,
			CreatedAt:  entity.CreatedAt,
		}
	}

	return &dto.AdminConfigListOut{
		List:       list,
		TotalCount: totalCount,
	}, nil
}
