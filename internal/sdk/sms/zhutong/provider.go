package zhutong

import (
	"github.com/gogf/gf/v2/net/gclient"

	"saas-dd-business/internal/sdk/sms"
)

func init() {
	sms.SetProvider(&provider{})
}

type provider struct{}

func (p *provider) Name() string {
	return providerName
}

func (p *provider) Options() *Options {
	return defaultOptions()
}

func (p *provider) New(options *Options) (sms.SMS, error) {
	return &ZhuTong{
		options: options,
		client:  gclient.New().ContentJson().SetTimeout(options.Timeout),
	}, nil
}
