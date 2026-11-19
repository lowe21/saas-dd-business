package region

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service/dto"
)

// OptionByDriver 司机区域选项
//
// 参数:
//   - ctx: 上下文
//   - in: 无
//
// 返回:
//   - out.Option: 选项
//   - err: 错误
func (r *Region) OptionByDriver(ctx context.Context, _ *dto.RegionOptionByDriverIn) (out *dto.RegionOptionByDriverOut, err error) {
	regionEntities, err := model.FindAll[po.Region](ctx, dao.Region, model.WithFields(dao.Region.RegionId, dao.Region.RegionName), model.WithCondition(gdb.Map{
		dao.Region.Status: true,
	}), model.WithOrder(
		dao.Region.Sort, model.Asc,
	), model.WithOrder(
		dao.Region.Id, model.Desc,
	))
	if err != nil {
		return
	}

	option := make([]*dto.RegionItem, len(regionEntities))
	for i, regionEntity := range regionEntities {
		option[i] = &dto.RegionItem{
			RegionID:   regionEntity.RegionId,
			RegionName: regionEntity.RegionName,
		}
	}

	return &dto.RegionOptionByDriverOut{
		Option: option,
	}, nil
}
