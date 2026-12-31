package dto

import (
	"github.com/gogf/gf/v2/frame/g"
)

type (
	SMSSendIn struct {
		PhoneNumber     string // 手机号码
		TemplateID      string // 模板编号
		TemplateContent g.Map  // 模板内容
	}
	SMSSendOut struct {
		MessageID string // 消息编号
	}
)
