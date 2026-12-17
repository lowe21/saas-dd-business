package dto

type (
	AdminInfoIn struct {
		AdminID string // 管理员编号
	}
	AdminInfoOut struct {
		PhoneNumber   string // 手机号码
		Name          string // 名称
		Password      string // 密码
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
		TokenID       string // 令牌编号
		SessionKey    string // 会话密钥
		IsRoot        bool   // 是否为超级管理员
		Status        string // 状态；NORMAL=正常，DISABLED=已禁用
		DisableReason string // 禁用原因
		Version       int    // 版本
	}
)
