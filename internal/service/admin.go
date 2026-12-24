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
	IAdmin interface {
		// CheckConfig 检查配置
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.RegionID: 区域编号
		//   - in.Region: 区域
		//   - in.OrderMode: 订单模式
		//   - in.DriverEmploymentList: 司机用工列表
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		CheckConfig(ctx context.Context, in *dto.AdminCheckConfigIn) (out *dto.AdminCheckConfigOut, err error)
		// ConfigAdd 添加配置
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.Region: 区域
		//   - in.OrderMode: 订单模式
		//   - in.DriverEmploymentList: 司机用工列表
		//
		// 返回:
		//   - out.RegionID: 区域编号
		//   - err: 错误
		ConfigAdd(ctx context.Context, in *dto.AdminConfigAddIn) (out *dto.AdminConfigAddOut, err error)
		// ConfigEdit 编辑配置
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.RegionID: 区域编号
		//   - in.Region: 区域
		//   - in.OrderMode: 订单模式
		//   - in.DriverEmploymentList: 司机用工列表
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		ConfigEdit(ctx context.Context, in *dto.AdminConfigEditIn) (out *dto.AdminConfigEditOut, err error)
		// ConfigInfo 配置信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.RegionID: 区域编号
		//
		// 返回:
		//   - out.Region: 区域
		//   - out.OrderMode: 订单模式
		//   - out.DriverEmploymentList: 司机用工列表
		//   - err: 错误
		ConfigInfo(ctx context.Context, in *dto.AdminConfigInfoIn) (out *dto.AdminConfigInfoOut, err error)
		// ConfigList 配置列表
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.PageNo: 页码
		//   - in.PageSize: 每页条数
		//
		// 返回:
		//   - out.List: 列表
		//   - out.TotalCount: 总数
		//   - err: 错误
		ConfigList(ctx context.Context, in *dto.AdminConfigListIn) (out *dto.AdminConfigListOut, err error)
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
		Info(ctx context.Context, in *dto.AdminInfoIn) (out *dto.AdminInfoOut, err error)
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
		InfoOrNil(ctx context.Context, in *dto.AdminInfoIn) (out *dto.AdminInfoOut, err error)
		// InfoByPhoneNumber 管理员信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.PhoneNumber: 手机号码
		//
		// 返回:
		//   - out.AdminID: 管理员编号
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
		InfoByPhoneNumber(ctx context.Context, in *dto.AdminInfoByPhoneNumberIn) (out *dto.AdminInfoByPhoneNumberOut, err error)
		// InfoByPhoneNumberOrNil 管理员信息，不存在则返回nil
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.PhoneNumber: 手机号码
		//
		// 返回:
		//   - out.AdminID: 管理员编号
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
		InfoByPhoneNumberOrNil(ctx context.Context, in *dto.AdminInfoByPhoneNumberIn) (out *dto.AdminInfoByPhoneNumberOut, err error)
		// PasswordLogin 管理员密码登录
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.PhoneNumber: 手机号码
		//   - in.Password: 密码
		//
		// 返回:
		//   - out.Token: 令牌
		//   - out.Expires: 到期时间
		//   - out.SessionKey: 会话密钥
		//   - err: 错误
		PasswordLogin(ctx context.Context, in *dto.AdminPasswordLoginIn) (out *dto.AdminPasswordLoginOut, err error)
		// SMSCode 短信验证码
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.PhoneNumber: 手机号码
		//
		// 返回:
		//   - out.Interval: 间隔时间；单位：秒
		//   - err: 错误
		SMSCode(ctx context.Context, in *dto.AdminSMSCodeIn) (out *dto.AdminSMSCodeOut, err error)
		// SMSLogin 管理员短信登录
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.PhoneNumber: 手机号码
		//   - in.SMSCode: 短信验证码
		//
		// 返回:
		//   - out.Token: 令牌
		//   - out.Expires: 到期时间
		//   - out.SessionKey: 会话密钥
		//   - err: 错误
		SMSLogin(ctx context.Context, in *dto.AdminSMSLoginIn) (out *dto.AdminSMSLoginOut, err error)
		// VerifyIP 校验IP地址
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.LoginIP: 登录IP地址
		//   - in.LastIP: 上次IP地址
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		VerifyIP(ctx context.Context, in *dto.AdminVerifyIPIn) (out *dto.AdminVerifyIPOut, err error)
		// VerifyPassword 校验密码
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.AdminID: 管理员编号
		//   - in.Password: 密码
		//   - in.HashedPassword: 哈希密码
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		VerifyPassword(ctx context.Context, in *dto.AdminVerifyPasswordIn) (out *dto.AdminVerifyPasswordOut, err error)
		// VerifySMSCode 校验短信验证码
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.AdminID: 管理员编号
		//   - in.SMSCode: 短信验证码
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		VerifySMSCode(ctx context.Context, in *dto.AdminVerifySMSCodeIn) (out *dto.AdminVerifySMSCodeOut, err error)
	}
)

var (
	localAdmin IAdmin
)

func Admin() IAdmin {
	if localAdmin == nil {
		panic("implement not found for interface IAdmin, forgot register?")
	}
	return localAdmin
}

func RegisterAdmin(i IAdmin) {
	localAdmin = i
}
