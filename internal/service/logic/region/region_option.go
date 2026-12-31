package region

import (
	"context"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service/dto"
)

// Option 区域选项
//
// 参数:
//   - ctx: 上下文
//   - in: 无
//
// 返回:
//   - out.Option: 选项
//   - err: 错误
func (r *Region) Option(ctx context.Context, _ *dto.RegionOptionIn) (out *dto.RegionOptionOut, err error) {
	entities, err := model.FindAll[po.Region](ctx, dao.Region, model.WithFields(
		dao.Region.RegionId, dao.Region.RegionName,
	), model.WithOrder(
		dao.Region.Sort, model.Asc,
	), model.WithOrder(
		dao.Region.CreatedAt, model.Asc,
	), model.WithOrder(
		dao.Region.Id, model.Desc,
	))
	if err != nil {
		return
	}

	option := make([]*dto.RegionOptionItem, len(entities))
	for i, entity := range entities {
		option[i] = &dto.RegionOptionItem{
			RegionID:   entity.RegionId,
			RegionName: entity.RegionName,
		}
	}

	return &dto.RegionOptionOut{
		Option: option,
	}, nil
}
