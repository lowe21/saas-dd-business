package v1

import (
	"github.com/gogf/gf/v2/frame/g"

	"github.com/lowe21/lxv/pkg/jwt"
)

type (
	SettingInfoReq struct {
		g.Meta `method:"post" path:"/setting/info" auth:"true" security:"jwt" tags:"用户" summary:"设置信息"`
		*jwt.Payload
	}
	SettingInfoRes struct {
		FriendHelpCall  bool `json:"friendHelpCall"  description:"朋友帮我叫代驾；true=开启，false=关闭"`
		TravelRecording bool `json:"travelRecording" description:"行程录音；true=开启，false=关闭"`
		TravelSharing   bool `json:"travelSharing"   description:"行程共享；true=开启，false=关闭"`
	}
)
