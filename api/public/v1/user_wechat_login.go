package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type (
	UserWechatLoginReq struct {
		g.Meta        `method:"post" path:"/user/wechat/login" tags:"公开" summary:"用户微信登录"`
		Code          string `json:"code"          valid:"required" description:"凭证"`
		EncryptedData string `json:"encryptedData" valid:"required" description:"加密数据"`
		IV            string `json:"iv"            valid:"required" description:"初始化向量"`
	}
	UserWechatLoginRes struct {
		Token      string `json:"token"      description:"令牌"`
		Expires    string `json:"expires"    description:"到期时间"`
		SessionKey string `json:"sessionKey" description:"会话密钥"`
	}
)
