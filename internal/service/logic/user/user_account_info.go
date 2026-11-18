package user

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

// AccountInfo 用户账户信息
//
// 参数:
//   - ctx: 上下文
//   - in.UserID: 用户编号
//
// 返回:
//   - out.Balance: 余额；单位：元
//   - out.TotalOrderCount: 总订单数
//   - out.TotalPaymentAmount: 总支付金额；单位：元
//   - out.Version: 乐观锁版本号
//   - err: 错误
func (u *User) AccountInfo(ctx context.Context, in *dto.UserAccountInfoIn) (out *dto.UserAccountInfoOut, err error) {
	userAccountInfoOut, err := service.User().AccountInfoOrNil(ctx, in)
	if err != nil {
		return
	}
	if userAccountInfoOut == nil {
		err = errcode.New(errcode.ErrValidationFailed, "用户账户不存在")
		return
	}

	return userAccountInfoOut, nil
}

// AccountInfoOrNil 用户账户信息，不存在则返回nil
//
// 参数:
//   - ctx: 上下文
//   - in.UserID: 用户编号
//
// 返回:
//   - out.Balance: 余额；单位：元
//   - out.TotalOrderCount: 总订单数
//   - out.TotalPaymentAmount: 总支付金额；单位：元
//   - out.Version: 乐观锁版本号
//   - err: 错误
func (u *User) AccountInfoOrNil(ctx context.Context, in *dto.UserAccountInfoIn) (out *dto.UserAccountInfoOut, err error) {
	userAccountEntity, err := model.FindOne[po.UserAccount](ctx, dao.UserAccount, model.WithUK(gdb.Map{
		dao.UserAccount.UserId: in.UserID,
	}))
	if err != nil || userAccountEntity == nil {
		return
	}

	return &dto.UserAccountInfoOut{
		Balance:            userAccountEntity.Balance,
		TotalOrderCount:    userAccountEntity.TotalOrderCount,
		TotalPaymentAmount: userAccountEntity.TotalPaymentAmount,
		Version:            userAccountEntity.Version,
	}, nil
}
