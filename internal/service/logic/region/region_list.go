package region

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service/dto"
)

// List 区域列表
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
func (r *Region) List(ctx context.Context, in *dto.RegionListIn) (out *dto.RegionListOut, err error) {
	entities, totalCount, err := model.FindList[po.Region](ctx, dao.Region, model.WithFields(
		dao.Region.RegionId, dao.Region.RegionName, dao.Region.Status, dao.Region.Sort, dao.Region.CreatedAt,
	), model.WithOrder(
		dao.Region.Sort, model.Asc,
	), model.WithOrder(
		dao.Region.Id, model.Desc,
	), model.WithPage(in.PageNo), model.WithLimit(in.PageSize))
	if err != nil {
		return
	}

	list := make([]*dto.RegionItem, len(entities))
	for i, entity := range entities {
		list[i] = &dto.RegionItem{
			RegionID:   entity.RegionId,
			RegionName: entity.RegionName,
			Status:     gconv.Bool(entity.Status),
			Sort:       entity.Sort,
			CreatedAt:  entity.CreatedAt,
		}
	}

	return &dto.RegionListOut{
		List:       list,
		TotalCount: totalCount,
	}, nil
}
