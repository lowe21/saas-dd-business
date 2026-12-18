package sms

import (
	"sync"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

const defaultProviderName = "zhutong"

type Options struct {
	ProviderName string
	overrides    map[string]any
}

var (
	factoryOptions *Options
	once           sync.Once
)

func defaultOptions() *Options {
	once.Do(func() {
		if err := g.Config().MustGet(nil, "sms").Scan(&factoryOptions); err != nil {
			panic(err)
		}
		if factoryOptions.ProviderName == "" {
			factoryOptions.ProviderName = defaultProviderName
		}
		if factoryOptions.overrides == nil {
			factoryOptions.overrides = make(map[string]any)
		}
	})

	return factoryOptions
}

type Option func(*Options)

func WithProviderName(providerName string) Option {
	return func(options *Options) {
		if providerName != "" {
			options.ProviderName = providerName
		}
	}
}

func WithUsername(username string) Option {
	return func(options *Options) {
		if username != "" {
			options.overrides["username"] = username
		}
	}
}

func WithPassword(password string) Option {
	return func(options *Options) {
		if password != "" {
			options.overrides["password"] = password
		}
	}
}

func WithSignature(signature string) Option {
	return func(options *Options) {
		if signature != "" {
			options.overrides["signature"] = signature
		}
	}
}

func WithTimeout(timeout time.Duration) Option {
	return func(options *Options) {
		if timeout > 0 {
			options.overrides["timeout"] = timeout
		}
	}
}

func WithDebug(debug bool) Option {
	return func(options *Options) {
		options.overrides["debug"] = debug
	}
}
