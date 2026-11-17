// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	"saas-dd-business/internal/service/dto"
)

type (
	IDriver interface {
		// GetLocation 获取司机定位
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//
		// 返回:
		//   - out.Longitude: 经度
		//   - out.Latitude: 纬度
		//   - err: 错误
		GetLocation(ctx context.Context, in *dto.DriverGetLocationIn) (out *dto.DriverGetLocationOut, err error)
		// GetLocationOrNil 获取司机定位，不存在则返回nil
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//
		// 返回:
		//   - out.Longitude: 经度
		//   - out.Latitude: 纬度
		//   - err: 错误
		GetLocationOrNil(ctx context.Context, in *dto.DriverGetLocationIn) (out *dto.DriverGetLocationOut, err error)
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
		Info(ctx context.Context, in *dto.DriverInfoIn) (out *dto.DriverInfoOut, err error)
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
		InfoOrNil(ctx context.Context, in *dto.DriverInfoIn) (out *dto.DriverInfoOut, err error)
		// SetLocation 设置司机定位
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.DriverID: 司机编号
		//   - in.Longitude: 经度
		//   - in.Latitude: 纬度
		//   - in.Timestamp: 时间戳；单位：毫秒
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		SetLocation(ctx context.Context, in *dto.DriverSetLocationIn) (out *dto.DriverSetLocationOut, err error)
	}
)

var (
	localDriver IDriver
)

func Driver() IDriver {
	if localDriver == nil {
		panic("implement not found for interface IDriver, forgot register?")
	}
	return localDriver
}

func RegisterDriver(i IDriver) {
	localDriver = i
}
