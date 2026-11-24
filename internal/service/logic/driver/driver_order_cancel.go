package driver

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service/dto"
)

// OrderCancel 司机取消订单
//
// 参数:
//   - ctx: 上下文
//   - in.DriverID: 司机编号
//   - in.Date: 日期
//
// 返回:
//   - out.CancelCountLeft: 剩余取消次数
//   - err: 错误
func (d *Driver) OrderCancel(ctx context.Context, in *dto.DriverOrderCancelIn) (out *dto.DriverOrderCancelOut, err error) {
	entity, err := model.FindOne[po.DriverOrderCancel](ctx, dao.DriverOrderCancel, model.WithUK(gdb.Map{
		dao.DriverOrderCancel.DriverId: in.DriverID,
		dao.DriverOrderCancel.Date:     in.Date,
	}))
	if err != nil {
		return
	}

	cancelCountLeft := constant.DriverDailyOrderCancelLimit
	if entity != nil {
		cancelCountLeft = max(cancelCountLeft-entity.CancelCount, 0)
	}

	return &dto.DriverOrderCancelOut{
		CancelCountLeft: cancelCountLeft,
	}, nil
}
