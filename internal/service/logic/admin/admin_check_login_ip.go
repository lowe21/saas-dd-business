package admin

import (
	"context"

	"github.com/lowe21/lxv/pkg/errcode"

	"saas-dd-business/internal/sdk/ip2region"
	"saas-dd-business/internal/service/dto"
)

// CheckLoginIP 检查登录IP地址
//
// 参数:
//   - ctx: 上下文
//   - in.LoginIP: 登录IP地址
//   - in.LastIP: 上次IP地址
//
// 返回:
//   - out: 无
//   - err: 错误
func (a *Admin) CheckLoginIP(ctx context.Context, in *dto.AdminCheckLoginIPIn) (out *dto.AdminCheckLoginIPOut, err error) {
	loginIPSearchResult, err := ip2region.Search(ctx, &ip2region.SearchParam{
		IP: in.LoginIP,
	})
	if err != nil {
		return
	}
	if loginIPSearchResult.Country == "" || loginIPSearchResult.Province == "" || loginIPSearchResult.City == "" {
		err = errcode.New(errcode.ErrValidationFailed, "为了您的账号安全，请使用短信登录")
		return
	}

	lastIPSearchResult, err := ip2region.Search(ctx, &ip2region.SearchParam{
		IP: in.LastIP,
	})
	if err != nil {
		return
	}
	if loginIPSearchResult.Country != lastIPSearchResult.Country || loginIPSearchResult.Province != lastIPSearchResult.Province || loginIPSearchResult.City != lastIPSearchResult.City {
		err = errcode.New(errcode.ErrValidationFailed, "登录地区发生变化，请使用短信登录")
		return
	}

	return &dto.AdminCheckLoginIPOut{}, nil
}
