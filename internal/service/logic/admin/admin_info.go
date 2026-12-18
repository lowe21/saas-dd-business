package admin

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/util/gconv"

	"github.com/lowe21/lxv/pkg/errcode"
	"github.com/lowe21/lxv/pkg/model"

	"saas-dd-business/internal/dao"
	"saas-dd-business/internal/dao/po"
	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

// Info 管理员信息
//
// 参数:
//   - ctx: 上下文
//   - in.AdminID: 管理员编号
//
// 返回:
//   - out.PhoneNumber: 手机号码
//   - out.Name: 名称
//   - out.Password: 密码
//   - out.IP: IP地址
//   - out.TokenID: 令牌编号
//   - out.SessionKey: 会话密钥
//   - out.IsRoot: 是否为超级管理员
//   - out.Status: 状态；NORMAL=正常，DISABLED=已禁用
//   - out.DisableReason: 禁用原因
//   - out.Version: 版本
//   - err: 错误
func (a *Admin) Info(ctx context.Context, in *dto.AdminInfoIn) (out *dto.AdminInfoOut, err error) {
	out, err = service.Admin().InfoOrNil(ctx, in)
	if err != nil {
		return
	}
	if out == nil {
		err = errcode.New(errcode.ErrNotFound, "管理员不存在")
	}

	return
}

// InfoOrNil 管理员信息，不存在则返回nil
//
// 参数:
//   - ctx: 上下文
//   - in.AdminID: 管理员编号
//
// 返回:
//   - out.PhoneNumber: 手机号码
//   - out.Name: 名称
//   - out.Password: 密码
//   - out.IP: IP地址
//   - out.TokenID: 令牌编号
//   - out.SessionKey: 会话密钥
//   - out.IsRoot: 是否为超级管理员
//   - out.Status: 状态；NORMAL=正常，DISABLED=已禁用
//   - out.DisableReason: 禁用原因
//   - out.Version: 版本
//   - err: 错误
func (a *Admin) InfoOrNil(ctx context.Context, in *dto.AdminInfoIn) (out *dto.AdminInfoOut, err error) {
	entity, err := model.FindOne[po.Admin](ctx, dao.Admin, model.WithUK(gdb.Map{
		dao.Admin.AdminId: in.AdminID,
	}))
	if err != nil || entity == nil {
		return
	}

	return &dto.AdminInfoOut{
		PhoneNumber:   entity.PhoneNumber,
		Name:          entity.Name,
		Password:      entity.Password,
		IP:            entity.Ip,
		TokenID:       entity.TokenId,
		SessionKey:    entity.SessionKey,
		IsRoot:        gconv.Bool(entity.IsRoot),
		Status:        entity.Status,
		DisableReason: entity.DisableReason,
		Version:       entity.Version,
	}, nil
}
