package oss

import (
	"context"

	"github.com/lowe21/lxv/pkg/factory"
)

type OSS interface {
	ProviderName() string
	GetBucket(context.Context, *GetBucketParam) (*GetBucketResult, error)
	CreateBucket(context.Context, *CreateBucketParam) (*CreateBucketResult, error)
	GetObject(context.Context, *GetObjectParam) (*GetObjectResult, error)
	DeleteObject(context.Context, *DeleteObjectParam) (*DeleteObjectResult, error)
	ObjectURL(context.Context, *ObjectURLParam) (*ObjectURLResult, error)
	UploadToken(context.Context, *UploadTokenParam) (*UploadTokenResult, error)
	Upload(context.Context, *UploadParam) (*UploadResult, error)
}

var ossFactory = factory.New[OSS]()

func SetProvider[O any](provider factory.Provider[OSS, O]) {
	ossFactory.SetProvider(provider)
}

func Instance(opts ...Option) (OSS, error) {
	options := new(*defaultOptions())
	options.overrides = make(map[string]any)

	for _, opt := range opts {
		if opt != nil {
			opt(options)
		}
	}

	return ossFactory.Instance(options.ProviderName, options.overrides)
}
