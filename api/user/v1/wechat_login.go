package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type (
	WechatLoginReq struct {
		g.Meta        `method:"post" path:"/wechat/login" tags:"用户" summary:"微信登录"`
		Code          string `json:"code"          valid:"required|max-length:32" description:"凭证"`
		EncryptedData string `json:"encryptedData" valid:"required"               description:"加密数据"`
		IV            string `json:"iv"            valid:"required"               description:"密文"`
	}
	WechatLoginRes struct {
		Token      string `json:"token"      description:"令牌"`
		Expires    string `json:"expires"    description:"到期时间"`
		SessionKey string `json:"sessionKey" description:"会话密钥"`
	}
)
