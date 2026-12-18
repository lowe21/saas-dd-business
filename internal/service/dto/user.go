package dto

import (
	"time"
)

type (
	UserAccountInfoIn struct {
		UserID string // 用户编号
	}
	UserAccountInfoOut struct {
		Balance            float64 // 余额；单位：元
		TotalOrderCount    int     // 总订单数
		TotalPaymentAmount float64 // 总支付金额；单位：元
		Version            int     // 版本
	}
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
		PhoneNumber   string // 手机号码
		Name          string // 名称
		Gender        string // 性别；MALE=男，FEMALE=女
		TokenID       string // 令牌编号
		SessionKey    string // 会话密钥
		Status        string // 状态；NORMAL=正常，DISABLED=已禁用
		DisableReason string // 禁用原因
		CreateReason  string // 创建原因
		Version       int    // 版本
	}
)

type (
	UserInfoByPhoneNumberIn struct {
		PhoneNumber string // 手机号码
	}
	UserInfoByPhoneNumberOut struct {
		UserID        string // 用户编号
		Name          string // 名称
		Gender        string // 性别；MALE=男，FEMALE=女
		TokenID       string // 令牌编号
		SessionKey    string // 会话密钥
		Status        string // 状态；NORMAL=正常，DISABLED=已禁用
		DisableReason string // 禁用原因
		CreateReason  string // 创建原因
		Version       int    // 版本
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
	UserOrderCurrentIn struct {
		UserID string // 用户编号
	}
	UserOrderCurrentOut struct {
		OrderID string // 订单编号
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
	UserSettingChangeIn struct {
		UserID string // 用户编号
		Item   string // 设置项
		Value  any    // 设置值
	}
	UserSettingChangeOut struct{}
)

type (
	UserSettingInfoIn struct {
		UserID string // 用户编号
	}
	UserSettingInfoOut struct {
		FriendHelpCall  bool // 朋友帮我叫代驾；true=开启，false=关闭
		TravelRecording bool // 行程录音；true=开启，false=关闭
		TravelSharing   bool // 行程共享；true=开启，false=关闭
		Version         int  // 版本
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

type (
	UserWechatLoginIn struct {
		Code          string // 凭证
		EncryptedData string // 加密数据
		IV            string // 初始化向量
	}
	UserWechatLoginOut struct {
		Token      string    // 令牌
		Expires    time.Time // 到期时间
		SessionKey string    // 会话密钥
	}
)
