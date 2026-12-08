package qiniu

import (
	"time"

	"github.com/qiniu/go-sdk/v7/storage"
	"github.com/qiniu/go-sdk/v7/storagev2/apis"
	"github.com/qiniu/go-sdk/v7/storagev2/credentials"
	"github.com/qiniu/go-sdk/v7/storagev2/http_client"
	"github.com/qiniu/go-sdk/v7/storagev2/objects"
	"github.com/qiniu/go-sdk/v7/storagev2/uploader"

	"github.com/gogf/gf/v2/os/gcache"

	"saas-dd-business/internal/sdk/oss"
)

func init() {
	oss.SetProvider(&provider{})
}

type provider struct{}

func (p *provider) Name() string {
	return providerName
}

func (p *provider) Options() *Options {
	return defaultOptions()
}

func (p *provider) New(options *Options) (oss.OSS, error) {
	credential := credentials.NewCredentials(options.AccessKey, options.SecretKey)
	httpOptions := http_client.Options{
		Credentials: credential,
	}

	return &QiNiu{
		options:     options,
		credentials: credential,
		storage:     apis.NewStorage(&httpOptions),
		objects: objects.NewObjectsManager(&objects.ObjectsManagerOptions{
			Options: httpOptions,
		}),
		policy: &storage.PutPolicy{
			Scope:        options.BucketName,
			Expires:      uint64(options.UploadTokenExpires / time.Second),
			ReturnBody:   options.UploadReturnBody,
			CallbackURL:  options.UploadCallbackURL,
			CallbackBody: options.UploadCallbackBody,
			SaveKey:      options.SaveKey,
		},
		uploader: uploader.NewUploadManager(&uploader.UploadManagerOptions{
			Options: httpOptions,
		}),
		buckets: &Buckets{
			cache: gcache.New(),
			ttl:   options.BucketCacheTTL,
		},
	}, nil
}
