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
	IUser interface {
		// AddOrGetUserID 添加用户，已存在则返回用户编号
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.PhoneNumber: 手机号码
		//   - in.Name: 名称
		//   - in.CreateReason: 创建原因
		//
		// 返回:
		//   - out.UserID: 用户编号
		//   - err: 错误
		AddOrGetUserID(ctx context.Context, in *dto.UserAddOrGetUserIDIn) (out *dto.UserAddOrGetUserIDOut, err error)
		// CheckOrderCreate 检查用户下单
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.UserID: 用户编号
		//
		// 返回:
		//   - out.PhoneNumber: 手机号码
		//   - out.Name: 名称
		//   - err: 错误
		CheckOrderCreate(ctx context.Context, in *dto.UserCheckOrderCreateIn) (out *dto.UserCheckOrderCreateOut, err error)
		// Info 用户信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.UserID: 用户编号
		//
		// 返回:
		//   - out.PhoneNumber: 手机号码
		//   - out.Name: 名称
		//   - out.Gender: 性别；MALE=男，FEMALE=女
		//   - out.TokenID: 令牌编号
		//   - out.SessionKey: 会话密钥
		//   - out.Status: 状态；NORMAL=正常，DISABLED=已禁用
		//   - out.DisableReason: 禁用原因
		//   - out.createReason: 创建原因
		//   - out.Version: 乐观锁版本号
		//   - err: 错误
		Info(ctx context.Context, in *dto.UserInfoIn) (out *dto.UserInfoOut, err error)
		// InfoOrNil 用户信息，不存在则返回nil
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.UserID: 用户编号
		//
		// 返回:
		//   - out.PhoneNumber: 手机号码
		//   - out.Name: 名称
		//   - out.Gender: 性别；MALE=男，FEMALE=女
		//   - out.TokenID: 令牌编号
		//   - out.SessionKey: 会话密钥
		//   - out.Status: 状态；NORMAL=正常，DISABLED=已禁用
		//   - out.DisableReason: 禁用原因
		//   - out.createReason: 创建原因
		//   - out.Version: 乐观锁版本号
		//   - err: 错误
		InfoOrNil(ctx context.Context, in *dto.UserInfoIn) (out *dto.UserInfoOut, err error)
		// InfoByPhoneNumber 用户信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.PhoneNumber: 手机号码
		//
		// 返回:
		//   - out.UserID: 用户编号
		//   - out.Name: 名称
		//   - out.Gender: 性别；MALE=男，FEMALE=女
		//   - out.TokenID: 令牌编号
		//   - out.SessionKey: 会话密钥
		//   - out.Status: 状态；NORMAL=正常，DISABLED=已禁用
		//   - out.DisableReason: 禁用原因
		//   - out.createReason: 创建原因
		//   - out.Version: 乐观锁版本号
		//   - err: 错误
		InfoByPhoneNumber(ctx context.Context, in *dto.UserInfoByPhoneNumberIn) (out *dto.UserInfoByPhoneNumberOut, err error)
		// InfoByPhoneNumberOrNil 用户信息，不存在则返回nil
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.PhoneNumber: 手机号码
		//
		// 返回:
		//   - out.UserID: 用户编号
		//   - out.Name: 名称
		//   - out.Gender: 性别；MALE=男，FEMALE=女
		//   - out.TokenID: 令牌编号
		//   - out.SessionKey: 会话密钥
		//   - out.Status: 状态；NORMAL=正常，DISABLED=已禁用
		//   - out.DisableReason: 禁用原因
		//   - out.createReason: 创建原因
		//   - out.Version: 乐观锁版本号
		//   - err: 错误
		InfoByPhoneNumberOrNil(ctx context.Context, in *dto.UserInfoByPhoneNumberIn) (out *dto.UserInfoByPhoneNumberOut, err error)
	}
)

var (
	localUser IUser
)

func User() IUser {
	if localUser == nil {
		panic("implement not found for interface IUser, forgot register?")
	}
	return localUser
}

func RegisterUser(i IUser) {
	localUser = i
}
