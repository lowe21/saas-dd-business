package admin

import (
	"context"

	"github.com/lowe21/lxv/pkg/errcode"

	"saas-dd-business/internal/constant"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// CheckLoginPhoneNumber 检查登录手机号码
//
// 参数:
//   - ctx: 上下文
//   - in.PhoneNumber: 手机号码
//
// 返回:
//   - out.AdminID: 管理员编号
//   - out.Password: 密码
//   - out.IP: IP地址
//   - err: 错误
func (a *Admin) CheckLoginPhoneNumber(ctx context.Context, in *dto.AdminCheckLoginPhoneNumberIn) (out *dto.AdminCheckLoginPhoneNumberOut, err error) {
	adminInfoOut, err := service.Admin().InfoByPhoneNumberOrNil(ctx, &dto.AdminInfoByPhoneNumberIn{
		PhoneNumber: in.PhoneNumber,
	})
	if err != nil {
		return
	}
	if adminInfoOut == nil {
		err = errcode.New(errcode.ErrNotFound, "账号不存在")
		return
	}
	if adminInfoOut.Status != constant.AdminStatusNormal {
		switch adminInfoOut.Status {
		case constant.AdminStatusDisabled:
			err = errcode.New(errcode.ErrValidationFailed, "账号已禁用")
		default:
			err = errcode.New(errcode.ErrValidationFailed, "账号状态无效")
		}
		return
	}

	return &dto.AdminCheckLoginPhoneNumberOut{
		AdminID:  adminInfoOut.AdminID,
		Password: adminInfoOut.Password,
		IP:       adminInfoOut.IP,
	}, nil
}
