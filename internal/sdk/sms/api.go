package sms

type (
	SendParam struct {
		PhoneNumber     string         // 手机号码
		TemplateID      string         // 模板编号
		TemplateContent map[string]any // 模板内容
	}
	SendResult struct {
		MessageID string // 消息编号
	}
)
