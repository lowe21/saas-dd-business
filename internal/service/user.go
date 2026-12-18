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
		//   - out.Version: 版本
		//   - err: 错误
		AccountInfo(ctx context.Context, in *dto.UserAccountInfoIn) (out *dto.UserAccountInfoOut, err error)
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
		//   - out.Version: 版本
		//   - err: 错误
		AccountInfoOrNil(ctx context.Context, in *dto.UserAccountInfoIn) (out *dto.UserAccountInfoOut, err error)
		// AddOrGetUserID 添加用户，存在则返回用户编号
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
		//   - out.CreateReason: 创建原因
		//   - out.Version: 版本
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
		//   - out.CreateReason: 创建原因
		//   - out.Version: 版本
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
		//   - out.CreateReason: 创建原因
		//   - out.Version: 版本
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
		//   - out.CreateReason: 创建原因
		//   - out.Version: 版本
		//   - err: 错误
		InfoByPhoneNumberOrNil(ctx context.Context, in *dto.UserInfoByPhoneNumberIn) (out *dto.UserInfoByPhoneNumberOut, err error)
		// OrderCancel 用户取消订单
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.UserID: 用户编号
		//   - in.Date: 日期
		//
		// 返回:
		//   - out.CancelCountLeft: 剩余取消次数
		//   - err: 错误
		OrderCancel(ctx context.Context, in *dto.UserOrderCancelIn) (out *dto.UserOrderCancelOut, err error)
		// OrderCurrent 用户当前订单
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.UserID: 用户编号
		//
		// 返回:
		//   - out.OrderID: 订单编号
		//   - err: 错误
		OrderCurrent(ctx context.Context, in *dto.UserOrderCurrentIn) (out *dto.UserOrderCurrentOut, err error)
		// OrderFriend 用户帮朋友叫
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.UserID: 用户编号
		//   - in.Date: 日期
		//
		// 返回:
		//   - out.OrderCountLeft: 剩余下单次数
		//   - err: 错误
		OrderFriend(ctx context.Context, in *dto.UserOrderFriendIn) (out *dto.UserOrderFriendOut, err error)
		// SettingChange 用户设置变更
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.UserID: 用户编号
		//   - in.Item: 设置项
		//   - in.Value: 设置值
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		SettingChange(ctx context.Context, in *dto.UserSettingChangeIn) (out *dto.UserSettingChangeOut, err error)
		// SettingInfo 用户设置信息
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.UserID: 用户编号
		//
		// 返回:
		//   - out.FriendHelpCall: 朋友帮我叫代驾；true=开启，false=关闭
		//   - out.TravelRecording: 行程录音；true=开启，false=关闭
		//   - out.TravelSharing: 行程共享；true=开启，false=关闭
		//   - out.Version: 版本
		//   - err: 错误
		SettingInfo(ctx context.Context, in *dto.UserSettingInfoIn) (out *dto.UserSettingInfoOut, err error)
		// UrgentContactAdd 用户添加紧急联系人
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.UserID: 用户编号
		//   - in.PhoneNumber: 紧急联系人手机号码
		//   - in.Name: 紧急联系人名称
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		UrgentContactAdd(ctx context.Context, in *dto.UserUrgentContactAddIn) (out *dto.UserUrgentContactAddOut, err error)
		// UrgentContactDelete 用户删除紧急联系人
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.UserID: 用户编号
		//   - in.PhoneNumber: 紧急联系人手机号码
		//
		// 返回:
		//   - out: 无
		//   - err: 错误
		UrgentContactDelete(ctx context.Context, in *dto.UserUrgentContactDeleteIn) (out *dto.UserUrgentContactDeleteOut, err error)
		// UrgentContactList 用户紧急联系人列表
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.UserID: 用户编号
		//
		// 返回:
		//   - out.List: 列表
		//   - err: 错误
		UrgentContactList(ctx context.Context, in *dto.UserUrgentContactListIn) (out *dto.UserUrgentContactListOut, err error)
		// WechatLogin 用户微信登录
		//
		// 参数:
		//   - ctx: 上下文
		//   - in.Code: 凭证
		//   - in.EncryptedData: 加密数据
		//   - in.IV: 初始化向量
		//
		// 返回:
		//   - out.Token: 令牌
		//   - out.Expires: 到期时间
		//   - out.SessionKey: 会话密钥
		//   - err: 错误
		WechatLogin(ctx context.Context, in *dto.UserWechatLoginIn) (out *dto.UserWechatLoginOut, err error)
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
