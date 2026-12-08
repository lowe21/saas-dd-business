package mini_program

import (
	"github.com/gogf/gf/v2/frame/g"
)

type Options struct {
	AppID     string
	AppSecret string
	Redis     struct {
		Host     string
		Username string
		Password string
		Database int
	}
}

func newOptions() *Options {
	options := &Options{}
	if err := g.Config().MustGet(nil, "wechat.driver.miniProgram").Scan(options); err != nil {
		panic(err)
	}

	return options
}
