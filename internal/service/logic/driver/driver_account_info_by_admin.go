package driver

import (
	"context"

	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// AccountInfoByAdmin 司机账户信息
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
//   - err: 错误
func (d *Driver) AccountInfoByAdmin(ctx context.Context, in *dto.DriverAccountInfoByAdminIn) (out *dto.DriverAccountInfoByAdminOut, err error) {
	driverAccountInfoOut, err := service.Driver().AccountInfo(ctx, &dto.DriverAccountInfoIn{
		DriverID: in.DriverID,
	})
	if err != nil {
		return
	}

	return &dto.DriverAccountInfoByAdminOut{
		Balance:           driverAccountInfoOut.Balance,
		WithdrawingAmount: driverAccountInfoOut.WithdrawingAmount,
		WithdrawnAmount:   driverAccountInfoOut.WithdrawnAmount,
		TotalOrderCount:   driverAccountInfoOut.TotalOrderCount,
		TotalIncomeAmount: driverAccountInfoOut.TotalIncomeAmount,
	}, nil
}
