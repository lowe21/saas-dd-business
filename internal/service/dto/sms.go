package dto

import (
	"github.com/gogf/gf/v2/frame/g"
)

type (
	SMSSentIn struct {
		PhoneNumber     string // 手机号码
		TemplateID      string // 模板编号
		TemplateContent g.Map  // 模板内容
	}
	SMSSentOut struct {
		MessageID string // 消息编号
	}
)
