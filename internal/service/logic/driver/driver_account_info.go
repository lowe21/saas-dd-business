package driver

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"

	"github.com/lowe21/lxv/pkg/errcode"
	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service"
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
//   - out.Version: 乐观锁版本号
//   - err: 错误
func (d *Driver) AccountInfo(ctx context.Context, in *dto.DriverAccountInfoIn) (out *dto.DriverAccountInfoOut, err error) {
	driverAccountInfoOut, err := service.Driver().AccountInfoOrNil(ctx, in)
	if err != nil {
		return
	}
	if driverAccountInfoOut == nil {
		err = errcode.New(errcode.ErrValidationFailed, "司机账户不存在")
		return
	}

	return driverAccountInfoOut, nil
}

// AccountInfoOrNil 司机账户信息，不存在则返回nil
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
//   - out.Version: 乐观锁版本号
//   - err: 错误
func (d *Driver) AccountInfoOrNil(ctx context.Context, in *dto.DriverAccountInfoIn) (out *dto.DriverAccountInfoOut, err error) {
	driverAccountEntity, err := model.FindOne[po.DriverAccount](ctx, dao.DriverAccount, model.WithUK(gdb.Map{
		dao.DriverAccount.DriverId: in.DriverID,
	}))
	if err != nil || driverAccountEntity == nil {
		return
	}

	return &dto.DriverAccountInfoOut{
		Balance:           driverAccountEntity.Balance,
		WithdrawingAmount: driverAccountEntity.WithdrawingAmount,
		WithdrawnAmount:   driverAccountEntity.WithdrawnAmount,
		TotalOrderCount:   driverAccountEntity.TotalOrderCount,
		TotalIncomeAmount: driverAccountEntity.TotalIncomeAmount,
		Version:           driverAccountEntity.Version,
	}, nil
}
