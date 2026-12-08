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

// InfoByPhoneNumber 司机信息
//
// 参数:
//   - ctx: 上下文
//   - in.PhoneNumber: 手机号码
//
// 返回:
//   - out.DriverID: 司机编号
//   - out.Name: 名称
//   - out.Gender: 性别；MALE=男，FEMALE=女
//   - out.Address: 住址
//   - out.Rate: 评分
//   - out.ServiceCount: 服务次数
//   - out.ApplicationID: 申请编号
//   - out.TokenID: 令牌编号
//   - out.SessionKey: 会话密钥
//   - out.Status: 状态；UNJOINED=未入驻，NORMAL=正常，DISABLED=已禁用
//   - out.DisableReason: 禁用原因
//   - out.Version: 版本
//   - err: 错误
func (d *Driver) InfoByPhoneNumber(ctx context.Context, in *dto.DriverInfoByPhoneNumberIn) (out *dto.DriverInfoByPhoneNumberOut, err error) {
	out, err = service.Driver().InfoByPhoneNumberOrNil(ctx, in)
	if err != nil {
		return
	}
	if out == nil {
		err = errcode.New(errcode.ErrNotFound, "司机不存在")
	}

	return
}

// InfoByPhoneNumberOrNil 司机信息，不存在则返回nil
//
// 参数:
//   - ctx: 上下文
//   - in.PhoneNumber: 手机号码
//
// 返回:
//   - out.DriverID: 司机编号
//   - out.Name: 名称
//   - out.Gender: 性别；MALE=男，FEMALE=女
//   - out.Address: 住址
//   - out.Rate: 评分
//   - out.ServiceCount: 服务次数
//   - out.ApplicationID: 申请编号
//   - out.TokenID: 令牌编号
//   - out.SessionKey: 会话密钥
//   - out.Status: 状态；UNJOINED=未入驻，NORMAL=正常，DISABLED=已禁用
//   - out.DisableReason: 禁用原因
//   - out.Version: 版本
//   - err: 错误
func (d *Driver) InfoByPhoneNumberOrNil(ctx context.Context, in *dto.DriverInfoByPhoneNumberIn) (out *dto.DriverInfoByPhoneNumberOut, err error) {
	entity, err := model.FindOne[po.Driver](ctx, dao.Driver, model.WithUK(gdb.Map{
		dao.Driver.PhoneNumber: in.PhoneNumber,
	}))
	if err != nil || entity == nil {
		return
	}

	return &dto.DriverInfoByPhoneNumberOut{
		DriverID:      entity.DriverId,
		Name:          entity.Name,
		Gender:        entity.Gender,
		Address:       entity.Address,
		Rate:          entity.Rate,
		ServiceCount:  entity.ServiceCount,
		ApplicationID: entity.ApplicationId,
		TokenID:       entity.TokenId,
		SessionKey:    entity.SessionKey,
		Status:        entity.Status,
		DisableReason: entity.DisableReason,
		Version:       entity.Version,
	}, nil
}
