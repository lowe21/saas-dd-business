package dto

type (
	UserAddOrGetUserIDIn struct {
		PhoneNumber  string // 手机号码
		Name         string // 名称
		CreateReason string // 创建原因
	}
	UserAddOrGetUserIDOut struct {
		UserID string // 用户编号
	}
)

type (
	UserCheckOrderCreateIn struct {
		UserID               string // 用户编号
		OrderType            string // 订单类型；MYSELF=给自己叫，FRIEND=帮朋友叫
		PassengerPhoneNumber string // 乘车人手机号码
		PaymentType          string // 支付类型；ORDERER=下单人支付，PASSENGER=乘车人支付
	}
	UserCheckOrderCreateOut struct {
		UserID               string // 用户编号
		OrdererPhoneNumber   string // 下单人手机号码
		OrdererName          string // 下单人名称
		PassengerPhoneNumber string // 乘车人手机号码
		PassengerName        string // 乘车人名称
		PaymentType          string // 支付类型；ORDERER=下单人支付，PASSENGER=乘车人支付
	}
)

type (
	UserInfoIn struct {
		UserID string // 用户编号
	}
	UserInfoOut struct {
		PhoneNumber   string // 手机号码
		Name          string // 名称
		Gender        string // 性别；MALE=男，FEMALE=女
		TokenID       string // 令牌编号
		SessionKey    string // 会话密钥
		Status        string // 状态；NORMAL=正常，DISABLED=已禁用
		DisableReason string // 禁用原因
		CreateReason  string // 创建原因
		Version       int    // 乐观锁版本号
	}
)

type (
	UserInfoByPhoneNumberIn struct {
		PhoneNumber string // 手机号码
	}
	UserInfoByPhoneNumberOut struct {
		UserID        string // 用户编号
		Name          string // 名称
		Gender        string // 性别；MALE=男，FEMALE=女
		TokenID       string // 令牌编号
		SessionKey    string // 会话密钥
		Status        string // 状态；NORMAL=正常，DISABLED=已禁用
		DisableReason string // 禁用原因
		CreateReason  string // 创建原因
		Version       int    // 乐观锁版本号
	}
)
