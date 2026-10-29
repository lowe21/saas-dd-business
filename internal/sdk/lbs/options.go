package lbs

import (
	"sync"

	"github.com/gogf/gf/v2/frame/g"
)

const defaultProviderName = "tencent"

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
		if err := g.Config().MustGet(nil, "lbs").Scan(&factoryOptions); err != nil {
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

func WithKey(key string) Option {
	return func(options *Options) {
		if key != "" {
			options.overrides["key"] = key
		}
	}
}
