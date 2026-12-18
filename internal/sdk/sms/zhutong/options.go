package zhutong

import (
	"sync"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
)

const (
	providerName = "zhutong"
	apiBaseURL   = "http://api.mix2.zthysms.com/v2"
	timeout      = "10s"
)

type Options struct {
	APIBaseURL string
	Username   string
	Password   string
	Signature  string
	Timeout    time.Duration
	Debug      bool
}

var (
	providerOptions *Options
	once            sync.Once
)

func defaultOptions() *Options {
	once.Do(func() {
		if err := g.Config().MustGet(nil, "sms."+providerName).Scan(&providerOptions); err != nil {
			panic(err)
		}
		if providerOptions.APIBaseURL == "" {
			providerOptions.APIBaseURL = apiBaseURL
		}
		if providerOptions.Timeout <= 0 {
			providerOptions.Timeout = gconv.Duration(timeout)
		}
	})

	return providerOptions
}
