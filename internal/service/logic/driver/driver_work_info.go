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
//   - out.Status: 状态；NOT_LISTENING=未听单，LISTENING=听单中，ACCEPTED=已接单，READIED=已就位，WAITING=等候中，DRIVING=行驶中，WAITING_MIDWAY=中途等候，ARRIVED=已到达
//   - out.Version: 乐观锁版本号
//   - err: 错误
func (d *Driver) WorkInfo(ctx context.Context, in *dto.DriverWorkInfoIn) (out *dto.DriverWorkInfoOut, err error) {
	driverWorkEntity, err := model.FindOne[po.DriverWork](ctx, dao.DriverWork, model.WithUK(gdb.Map{
		dao.DriverWork.DriverId: in.DriverID,
	}))
	if err != nil {
		return
	}
	if driverWorkEntity == nil {
		out = &dto.DriverWorkInfoOut{
			Status: constant.DriverWorkStatusNotListening,
		}
		return
	}

	return &dto.DriverWorkInfoOut{
		OrderID:  driverWorkEntity.OrderId,
		RegionID: driverWorkEntity.RegionId,
		IsOnline: gconv.Bool(driverWorkEntity.IsOnline),
		Status:   driverWorkEntity.Status,
		Version:  driverWorkEntity.Version,
	}, nil
}
