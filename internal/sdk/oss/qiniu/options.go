package qiniu

import (
	"sync"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
)

const (
	providerName       = "qiniu"
	bucketCacheTTL     = "1h"
	privateURLTTL      = "30m"
	uploadTokenExpires = "15m"
	uploadReturnBody   = `{"uuid":"$(uuid)","bucketName":"$(bucket)","hash":"$(etag)","key":"$(key)","name":"$(fname)","size":$(fsize),"mimeType":"$(mimeType)"}`
	uploadCallbackBody = "uuid=$(uuid)&bucketName=$(bucket)&hash=$(etag)&key=$(key)&name=$(fname)&size=$(fsize)&mimeType=$(mimeType)"
	saveKey            = "$(x:key)$(ext)"
)

type Options struct {
	AccessKey          string
	SecretKey          string
	BucketName         string
	BucketDomain       string
	BucketCacheTTL     time.Duration
	PrivateURLTTL      time.Duration
	UploadTokenExpires time.Duration
	UploadReturnBody   string
	UploadCallbackURL  string
	UploadCallbackBody string
	SaveKey            string
}

var (
	providerOptions *Options
	once            sync.Once
)

func defaultOptions() *Options {
	once.Do(func() {
		if err := g.Config().MustGet(nil, "oss."+providerName).Scan(&providerOptions); err != nil {
			panic(err)
		}
		if providerOptions.BucketCacheTTL <= 0 {
			providerOptions.BucketCacheTTL = gconv.Duration(bucketCacheTTL)
		}
		if providerOptions.PrivateURLTTL <= 0 {
			providerOptions.PrivateURLTTL = gconv.Duration(privateURLTTL)
		}
		if providerOptions.UploadTokenExpires <= 0 {
			providerOptions.UploadTokenExpires = gconv.Duration(uploadTokenExpires)
		}
		if providerOptions.UploadReturnBody == "" {
			providerOptions.UploadReturnBody = uploadReturnBody
		}
		if providerOptions.UploadCallbackBody == "" {
			providerOptions.UploadCallbackBody = uploadCallbackBody
		}
		if providerOptions.SaveKey == "" {
			providerOptions.SaveKey = saveKey
		}
	})

	return providerOptions
}
