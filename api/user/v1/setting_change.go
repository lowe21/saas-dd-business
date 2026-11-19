package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	SettingChangeReq struct {
		g.Meta `method:"post" path:"/setting/change" auth:"true" security:"jwt" tags:"用户" summary:"设置变更"`
		*jwt.Payload
		Item  string `json:"item"  valid:"required|in:FRIEND_HELP_CALL,TRAVEL_RECORDING,TRAVEL_SHARING" description:"设置项；FRIEND_HELP_CALL=朋友帮我叫代驾，TRAVEL_RECORDING=行程录音，TRAVEL_SHARING=行程共享"`
		Value any    `json:"value" valid:"required"                                                     description:"设置值"`
	}
	SettingChangeRes struct{}
)
