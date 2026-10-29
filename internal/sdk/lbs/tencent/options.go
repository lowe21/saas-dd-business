package tencent

import (
	"sync"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
)

const (
	providerName = "tencent"
	apiBaseURL   = "https://apis.map.qq.com"
	timeout      = "10s"
)

type Options struct {
	APIBaseURL string
	Key        string
	Timeout    time.Duration
	Debug      bool
}

var (
	providerOptions *Options
	once            sync.Once
)

func defaultOptions() *Options {
	once.Do(func() {
		if err := g.Config().MustGet(nil, "lbs."+providerName).Scan(&providerOptions); err != nil {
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
