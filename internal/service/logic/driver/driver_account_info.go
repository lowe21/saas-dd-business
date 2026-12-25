package driver

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"

	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service/dto"
)

// AccountInfo 司机账户信息
//
// 参数:
//   - ctx: 上下文
//   - in.DriverID: 司机编号
//
// 返回:
//   - out.Balance: 余额；单位：元
//   - out.WithdrawingAmount: 提现中金额；单位：元
//   - out.WithdrawnAmount: 已提现金额；单位：元
//   - out.TotalOrderCount: 总订单数
//   - out.TotalIncomeAmount: 总收入金额；单位：元
//   - out.Version: 版本
//   - err: 错误
func (d *Driver) AccountInfo(ctx context.Context, in *dto.DriverAccountInfoIn) (out *dto.DriverAccountInfoOut, err error) {
	defer func() {
		if err == nil && out == nil {
			out = &dto.DriverAccountInfoOut{}
		}
	}()

	entity, err := model.FindOne[po.DriverAccount](ctx, dao.DriverAccount, model.WithUK(gdb.Map{
		dao.DriverAccount.DriverId: in.DriverID,
	}))
	if err != nil || entity == nil {
		return
	}

	return &dto.DriverAccountInfoOut{
		Balance:           entity.Balance,
		WithdrawingAmount: entity.WithdrawingAmount,
		WithdrawnAmount:   entity.WithdrawnAmount,
		TotalOrderCount:   entity.TotalOrderCount,
		TotalIncomeAmount: entity.TotalIncomeAmount,
		Version:           entity.Version,
	}, nil
}
