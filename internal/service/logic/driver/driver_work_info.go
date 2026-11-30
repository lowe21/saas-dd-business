package driver

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/util/gconv"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service/dto"
)

// WorkInfo 司机工作信息
//
// 参数:
//   - ctx: 上下文
//   - in.DriverID: 司机编号
//
// 返回:
//   - out.OrderID: 订单编号
//   - out.RegionID: 区域编号
//   - out.IsOnline: 是否在线
//   - out.IsListening: 是否听单
//   - out.Status: 状态；IDLE=空闲，WAITING_ACCEPT=等待接单，ACCEPTED=已接单，GOING_ORIGIN=前往出发地，ARRIVED_ORIGIN=已到达出发地，WAITING=等候中，DRIVING=行驶中，WAITING_MIDWAY=中途等候，ARRIVED_DESTINATION=已到达目的地
//   - out.Version: 乐观锁版本号
//   - err: 错误
func (d *Driver) WorkInfo(ctx context.Context, in *dto.DriverWorkInfoIn) (out *dto.DriverWorkInfoOut, err error) {
	defer func() {
		if err == nil && out == nil {
			out = &dto.DriverWorkInfoOut{
				Status: constant.DriverWorkStatusIdle,
			}
		}
	}()

	entity, err := model.FindOne[po.DriverWork](ctx, dao.DriverWork, model.WithUK(gdb.Map{
		dao.DriverWork.DriverId: in.DriverID,
	}))
	if err != nil || entity == nil {
		return
	}

	return &dto.DriverWorkInfoOut{
		OrderID:     entity.OrderId,
		RegionID:    entity.RegionId,
		IsOnline:    gconv.Bool(entity.IsOnline),
		IsListening: gconv.Bool(entity.IsListening),
		Status:      entity.Status,
		Version:     entity.Version,
	}, nil
}
