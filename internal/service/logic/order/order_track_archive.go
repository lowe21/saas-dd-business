package order

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/do"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// TrackArchive 订单轨迹归档
//
// 参数:
//   - ctx: 上下文
//   - in: 无
//
// 返回:
//   - out: 无
//   - err: 错误
func (o *Order) TrackArchive(ctx context.Context, _ *dto.OrderTrackArchiveIn) (out *dto.OrderTrackArchiveOut, err error) {
	id := uint64(0)
	now := gtime.Now()

	for {
		entities, modErr := model.FindAll[po.OrderTrackArchive](ctx, dao.OrderTrackArchive, model.WithFields(
			dao.OrderTrackArchive.Id, dao.OrderTrackArchive.OrderId,
		), model.WithCondition(gdb.Map{
			model.WhereGT(dao.OrderTrackArchive.Id):      id,
			model.WhereLTE(dao.OrderTrackArchive.NextAt): now,
		}), model.WithOrder(
			dao.OrderTrackArchive.Id, model.Asc,
		), model.WithLimit(constant.OrderTrackArchiveLimit))
		if modErr != nil {
			err = modErr
			return
		}
		if len(entities) == 0 {
			break
		}

		for _, entity := range entities {
			if modErr = model.UpdateOneOrFail[po.OrderTrackArchive](ctx, dao.OrderTrackArchive, &do.OrderTrackArchive{
				NextAt: gtime.Now().Add(constant.OrderTrackArchiveRetryDelay),
			}, model.WithUK(gdb.Map{
				dao.OrderTrackArchive.OrderId: entity.OrderId,
			}), model.WithCondition(gdb.Map{
				model.WhereLTE(dao.OrderTrackArchive.NextAt): now,
			})); modErr != nil {
				g.Log().Error(ctx, modErr)
				continue
			}

			for range constant.OrderTrackArchiveMaxBatches {
				orderTrackSyncOut, svcErr := service.Order().TrackSync(ctx, &dto.OrderTrackSyncIn{
					OrderID: entity.OrderId,
				})
				if svcErr != nil {
					g.Log().Error(ctx, svcErr)
					break
				}
				if !orderTrackSyncOut.Status {
					continue
				}

				if _, modErr = model.DeleteOne[po.OrderTrackArchive](ctx, dao.OrderTrackArchive, model.WithUK(gdb.Map{
					dao.OrderTrackArchive.OrderId: entity.OrderId,
				})); modErr != nil {
					g.Log().Error(ctx, modErr)
				}
				break
			}
		}

		id = entities[len(entities)-1].Id
	}

	return &dto.OrderTrackArchiveOut{}, nil
}
