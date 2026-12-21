package zhutong

type CommonResult struct {
	Code int    `json:"code"` // 返回码
	Msg  string `json:"msg"`  // 返回信息
}

type (
	SendSmsTpParams struct {
		Username  string             `json:"username"`  // 用户名
		Password  string             `json:"password"`  // 密码
		Signature string             `json:"signature"` // 签名
		TKey      string             `json:"tKey"`      // 密钥
		TpID      string             `json:"tpId"`      // 模板编号
		Records   []*SendSmsTpRecord `json:"records"`   // 记录
	}
	SendSmsTpResult struct {
		TpID  string `json:"tpId"`  // 模板编号
		MsgID string `json:"msgId"` // 消息编号
	}
	SendSmsTpRecord struct {
		Mobile    string         `json:"mobile"`    // 手机
		TpContent map[string]any `json:"tpContent"` // 模板内容
	}
)
