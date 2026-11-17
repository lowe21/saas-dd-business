package dto

import (
	"github.com/gogf/gf/v2/os/gtime"
)

type (
	UserAddOrGetUserIDIn struct {
		PhoneNumber  string // 手机号码
		Name         string // 名称
		CreateReason string // 创建原因
	}
	UserAddOrGetUserIDOut struct {
		UserID string // 用户编号
	}
)

type (
	UserInfoIn struct {
		UserID string // 用户编号
	}
	UserInfoOut struct {
		PhoneNumber   string      // 手机号码
		Name          string      // 名称
		Gender        string      // 性别；MALE=男，FEMALE=女
		TokenID       string      // 令牌编号
		SessionKey    string      // 会话密钥
		Status        string      // 状态；NORMAL=正常，DISABLED=已禁用
		DisableReason string      // 禁用原因
		CreateReason  string      // 创建原因
		CreatedAt     *gtime.Time // 创建时间
		UpdatedAt     *gtime.Time // 更新时间
		Version       int         // 乐观锁版本号
	}
)

type (
	UserInfoByPhoneNumberIn struct {
		PhoneNumber string // 手机号码
	}
	UserInfoByPhoneNumberOut struct {
		UserID        string      // 用户编号
		Name          string      // 名称
		Gender        string      // 性别；MALE=男，FEMALE=女
		TokenID       string      // 令牌编号
		SessionKey    string      // 会话密钥
		Status        string      // 状态；NORMAL=正常，DISABLED=已禁用
		DisableReason string      // 禁用原因
		CreateReason  string      // 创建原因
		CreatedAt     *gtime.Time // 创建时间
		UpdatedAt     *gtime.Time // 更新时间
		Version       int         // 乐观锁版本号
	}
)

type (
	UserOrderIn struct {
		UserID string // 用户编号
	}
	UserOrderOut struct {
		OrderID string // 订单编号
	}
)

type (
	UserOrderCancelIn struct {
		UserID string // 用户编号
		Date   string // 日期
	}
	UserOrderCancelOut struct {
		CancelCountLeft int // 剩余取消次数
	}
)

type (
	UserOrderFriendIn struct {
		UserID string // 用户编号
		Date   string // 日期
	}
	UserOrderFriendOut struct {
		OrderCountLeft int // 剩余下单次数
	}
)

type (
	UserSettingIn struct {
		UserID string // 用户编号
		Item   string // 设置项
		Value  any    // 设置值
	}
	UserSettingOut struct{}
)

type (
	UserSettingInfoIn struct {
		UserID string // 用户编号
	}
	UserSettingInfoOut struct {
		FriendHelpCall  bool        // 朋友帮我叫代驾；true=开启，false=关闭
		TravelRecording bool        // 行程录音；true=开启，false=关闭
		TravelSharing   bool        // 行程共享；true=开启，false=关闭
		CreatedAt       *gtime.Time // 创建时间
		UpdatedAt       *gtime.Time // 更新时间
		Version         int         // 乐观锁版本号
	}
)

type (
	UserUrgentContactAddIn struct {
		UserID      string // 用户编号
		PhoneNumber string // 紧急联系人手机号码
		Name        string // 紧急联系人名称
	}
	UserUrgentContactAddOut struct{}
)

type (
	UserUrgentContactDeleteIn struct {
		UserID      string // 用户编号
		PhoneNumber string // 紧急联系人手机号码
	}
	UserUrgentContactDeleteOut struct{}
)

type (
	UserUrgentContactListIn struct {
		UserID string // 用户编号
	}
	UserUrgentContactListOut struct {
		List []*UserUrgentContactItem // 列表
	}
	UserUrgentContactItem struct {
		PhoneNumber string // 紧急联系人手机号码
		Name        string // 紧急联系人名称
	}
)
