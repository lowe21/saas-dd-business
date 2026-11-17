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

// Info 司机信息
//
// 参数:
//   - ctx: 上下文
//   - in.DriverID: 司机编号
//
// 返回:
//   - out.PhoneNumber: 手机号码
//   - out.Name: 名称
//   - out.Gender: 性别；MALE=男，FEMALE=女
//   - out.Address: 住址
//   - out.Rate: 评分
//   - out.ServiceCount: 服务次数
//   - out.TokenID: 令牌编号
//   - out.SessionKey: 会话密钥
//   - out.Status: 状态；UNJOINED=未入驻，NORMAL=正常，DISABLED=已禁用
//   - out.DisableReason: 禁用原因
//   - out.CreatedAt: 创建时间
//   - out.UpdatedAt: 更新时间
//   - out.Version: 乐观锁版本号
//   - err: 错误
func (d *Driver) Info(ctx context.Context, in *dto.DriverInfoIn) (out *dto.DriverInfoOut, err error) {
	driverInfoOut, err := service.Driver().InfoOrNil(ctx, in)
	if err != nil {
		return
	}
	if driverInfoOut == nil {
		err = errcode.New(errcode.ErrValidationFailed, "司机不存在")
		return
	}

	return driverInfoOut, nil
}

// InfoOrNil 司机信息，不存在则返回nil
//
// 参数:
//   - ctx: 上下文
//   - in.DriverID: 司机编号
//
// 返回:
//   - out.PhoneNumber: 手机号码
//   - out.Name: 名称
//   - out.Gender: 性别；MALE=男，FEMALE=女
//   - out.Address: 住址
//   - out.Rate: 评分
//   - out.ServiceCount: 服务次数
//   - out.TokenID: 令牌编号
//   - out.SessionKey: 会话密钥
//   - out.Status: 状态；UNJOINED=未入驻，NORMAL=正常，DISABLED=已禁用
//   - out.DisableReason: 禁用原因
//   - out.CreatedAt: 创建时间
//   - out.UpdatedAt: 更新时间
//   - out.Version: 乐观锁版本号
//   - err: 错误
func (d *Driver) InfoOrNil(ctx context.Context, in *dto.DriverInfoIn) (out *dto.DriverInfoOut, err error) {
	driverEntity, err := model.FindOne[po.Driver](ctx, dao.Driver, model.WithUK(gdb.Map{
		dao.Driver.DriverId: in.DriverID,
	}))
	if err != nil || driverEntity == nil {
		return
	}

	return &dto.DriverInfoOut{
		PhoneNumber:   driverEntity.PhoneNumber,
		Name:          driverEntity.Name,
		Gender:        driverEntity.Gender,
		Address:       driverEntity.Address,
		Rate:          driverEntity.Rate,
		ServiceCount:  driverEntity.ServiceCount,
		TokenID:       driverEntity.TokenId,
		SessionKey:    driverEntity.SessionKey,
		Status:        driverEntity.Status,
		DisableReason: driverEntity.DisableReason,
		CreatedAt:     driverEntity.CreatedAt,
		UpdatedAt:     driverEntity.UpdatedAt,
		Version:       driverEntity.Version,
	}, nil
}
