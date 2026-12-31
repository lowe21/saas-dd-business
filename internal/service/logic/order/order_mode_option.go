package order

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service/dto"
)

// ModelOption 订单模式选项
//
// 参数:
//   - ctx: 上下文
//   - in.RegionID: 区域编号
//
// 返回:
//   - out.Option: 选项
//   - err: 错误
func (o *Order) ModelOption(ctx context.Context, in *dto.OrderModeOptionIn) (out *dto.OrderModeOptionOut, err error) {
	entities, err := model.FindAll[po.OrderMode](ctx, dao.OrderMode, model.WithFields(
		dao.OrderMode.ModeId, dao.OrderMode.ModeName,
	), model.WithCondition(gdb.Map{
		dao.OrderMode.RegionId: in.RegionID,
		dao.OrderMode.Status:   true,
	}), model.WithOrder(
		dao.OrderMode.CreatedAt, model.Desc,
	), model.WithOrder(
		dao.OrderMode.Id, model.Desc,
	))
	if err != nil {
		return
	}

	option := make([]*dto.OrderModeOptionItem, len(entities))
	for i, entity := range entities {
		option[i] = &dto.OrderModeOptionItem{
			ModeID:   entity.ModeId,
			ModeName: entity.ModeName,
		}
	}

	return &dto.OrderModeOptionOut{
		Option: option,
	}, nil
}
