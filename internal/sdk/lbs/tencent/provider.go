package tencent

import (
	"github.com/gogf/gf/v2/net/gclient"

	"saas-dd-business/internal/sdk/lbs"
)

func init() {
	lbs.SetProvider(&provider{})
}

type provider struct{}

func (p *provider) Name() string {
	return providerName
}

func (p *provider) Options() *Options {
	return defaultOptions()
}

func (p *provider) New(options *Options) (lbs.LBS, error) {
	return &Tencent{
		options: options,
		client:  gclient.New().ContentJson().SetTimeout(options.Timeout),
	}, nil
}
