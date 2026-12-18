package sms

import (
	"context"

	"github.com/lowe21/lxv/pkg/factory"
)

type SMS interface {
	Send(context.Context, *SendParam) (*SendResult, error)
}

var smsFactory = factory.New[SMS]()

func SetProvider[O any](provider factory.Provider[SMS, O]) {
	smsFactory.SetProvider(provider)
}

func Instance(opts ...Option) (SMS, error) {
	options := new(*defaultOptions())
	options.overrides = make(map[string]any)

	for _, opt := range opts {
		if opt != nil {
			opt(options)
		}
	}

	return smsFactory.Instance(options.ProviderName, options.overrides)
}
