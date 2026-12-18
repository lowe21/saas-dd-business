package ip2region

type (
	SearchParam struct {
		IP string // IP地址
	}
	SearchResult struct {
		Country  string // 国家
		Province string // 省份
		City     string // 城市
	}
)
