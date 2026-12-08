package oss

import (
	"sync"

	"github.com/gogf/gf/v2/frame/g"
)

const defaultProviderName = "qiniu"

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
		if err := g.Config().MustGet(nil, "oss").Scan(&factoryOptions); err != nil {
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

func WithAccessKey(accessKey string) Option {
	return func(options *Options) {
		if accessKey != "" {
			options.overrides["accessKey"] = accessKey
		}
	}
}

func WithSecretKey(secretKey string) Option {
	return func(options *Options) {
		if secretKey != "" {
			options.overrides["secretKey"] = secretKey
		}
	}
}

func WithBucketName(bucketName string) Option {
	return func(options *Options) {
		if bucketName != "" {
			options.overrides["bucketName"] = bucketName
		}
	}
}

func WithBucketDomain(bucketDomain string) Option {
	return func(options *Options) {
		if bucketDomain != "" {
			options.overrides["bucketDomain"] = bucketDomain
		}
	}
}

func WithUploadCallbackURL(uploadCallbackURL string) Option {
	return func(options *Options) {
		if uploadCallbackURL != "" {
			options.overrides["uploadCallbackURL"] = uploadCallbackURL
		}
	}
}
