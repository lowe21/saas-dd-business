package sms

type (
	SendParam struct {
		PhoneNumber     string         // 手机号码
		TemplateID      string         // 模版编号
		TemplateContent map[string]any // 模版内容
	}
	SendResult struct {
		MessageID string // 消息编号
	}
)
