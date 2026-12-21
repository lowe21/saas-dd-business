package dto

import (
	"time"
)

type (
	AdminInfoIn struct {
		AdminID string // 管理员编号
	}
	AdminInfoOut struct {
		PhoneNumber   string // 手机号码
		Name          string // 名称
		Password      string // 密码
		IP            string // IP地址
		TokenID       string // 令牌编号
		SessionKey    string // 会话密钥
		IsRoot        bool   // 是否为超级管理员
		Status        string // 状态；NORMAL=正常，DISABLED=已禁用
		DisableReason string // 禁用原因
		Version       int    // 版本
	}
)

type (
	AdminInfoByPhoneNumberIn struct {
		PhoneNumber string // 手机号码
	}
	AdminInfoByPhoneNumberOut struct {
		AdminID       string // 管理员编号
		Name          string // 名称
		Password      string // 密码
		IP            string // IP地址
		TokenID       string // 令牌编号
		SessionKey    string // 会话密钥
		IsRoot        bool   // 是否为超级管理员
		Status        string // 状态；NORMAL=正常，DISABLED=已禁用
		DisableReason string // 禁用原因
		Version       int    // 版本
	}
)

type (
	AdminPasswordLoginIn struct {
		PhoneNumber string // 手机号码
		Password    string // 密码
	}
	AdminPasswordLoginOut struct {
		Token      string    // 令牌
		Expires    time.Time // 到期时间
		SessionKey string    // 会话密钥
	}
)

type (
	AdminSMSCodeIn struct {
		PhoneNumber string // 手机号码
	}
	AdminSMSCodeOut struct {
		Interval int // 间隔时间；单位：秒
	}
)

type (
	AdminSMSLoginIn struct {
		PhoneNumber string // 手机号码
		SMSCode     string // 短信验证码
	}
	AdminSMSLoginOut struct {
		Token      string    // 令牌
		Expires    time.Time // 到期时间
		SessionKey string    // 会话密钥
	}
)

type (
	AdminVerifyIPIn struct {
		LoginIP string // 登录IP地址
		LastIP  string // 上次IP地址
	}
	AdminVerifyIPOut struct{}
)

type (
	AdminVerifyPasswordIn struct {
		AdminID        string // 管理员编号
		Password       string // 密码
		HashedPassword string // 哈希密码
	}
	AdminVerifyPasswordOut struct{}
)

type (
	AdminVerifySMSCodeIn struct {
		AdminID string // 管理员编号
		SMSCode string // 短信验证码
	}
	AdminVerifySMSCodeOut struct{}
)
