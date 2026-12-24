package admin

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

// SMSInfo 管理员短信信息
//
// 参数:
//   - ctx: 上下文
//   - in.AdminID: 管理员编号
//
// 返回:
//   - out.SMSCode: 短信验证码
//   - out.SentAt: 发送时间
//   - out.ExpiredAt: 到期时间
//   - out.Version: 版本
//   - err: 错误
func (a *Admin) SMSInfo(ctx context.Context, in *dto.AdminSMSInfoIn) (out *dto.AdminSMSInfoOut, err error) {
	out, err = service.Admin().SMSInfoOrNil(ctx, in)
	if err != nil {
		return
	}
	if out == nil {
		err = errcode.New(errcode.ErrNotFound, "管理员短信不存在")
	}

	return
}

// SMSInfoOrNil 管理员短信信息，不存在则返回nil
//
// 参数:
//   - ctx: 上下文
//   - in.AdminID: 管理员编号
//
// 返回:
//   - out.SMSCode: 短信验证码
//   - out.SentAt: 发送时间
//   - out.ExpiredAt: 到期时间
//   - out.Version: 版本
//   - err: 错误
func (a *Admin) SMSInfoOrNil(ctx context.Context, in *dto.AdminSMSInfoIn) (out *dto.AdminSMSInfoOut, err error) {
	entity, err := model.FindOne[po.AdminSms](ctx, dao.AdminSms, model.WithUK(gdb.Map{
		dao.AdminSms.AdminId: in.AdminID,
	}))
	if err != nil || entity == nil {
		return
	}

	return &dto.AdminSMSInfoOut{
		SMSCode:   entity.SmsCode,
		SentAt:    entity.SentAt,
		ExpiredAt: entity.ExpiredAt,
		Version:   entity.Version,
	}, nil
}
