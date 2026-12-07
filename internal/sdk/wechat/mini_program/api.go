package mini_program

type (
	LoginParam struct {
		Code          string // 凭证
		EncryptedData string // 加密数据
		IV            string // 密文
	}
	LoginResult struct {
		OpenID      string // openid
		UnionID     string // unionid
		PhoneNumber string // 手机号码
		NickName    string // 昵称
		Gender      string // 性别；MALE=男，FEMALE=女
		AvatarURL   string // 头像URL
	}
)
