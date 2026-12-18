package qiniu

import (
	"context"
	"time"

	"github.com/qiniu/go-sdk/v7/auth"
	"github.com/qiniu/go-sdk/v7/storage"
	"github.com/qiniu/go-sdk/v7/storagev2/apis"
	"github.com/qiniu/go-sdk/v7/storagev2/objects"
	"github.com/qiniu/go-sdk/v7/storagev2/uploader"
	"github.com/qiniu/go-sdk/v7/storagev2/uptoken"

	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/text/gregex"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/grand"
	"github.com/gogf/gf/v2/util/guid"

	"saas-dd-business/internal/sdk/oss"
)

type QiNiu struct {
	options     *Options
	credentials *auth.Credentials
	storage     *apis.Storage
	objects     *objects.ObjectsManager
	policy      *storage.PutPolicy
	uploader    *uploader.UploadManager
	buckets     *Buckets
}

func (q *QiNiu) ProviderName() string {
	return providerName
}

func (q *QiNiu) GetBucket(ctx context.Context, param *oss.GetBucketParam) (result *oss.GetBucketResult, err error) {
	return q.buckets.Get(ctx, param.BucketName, func(ctx context.Context) (result *oss.GetBucketResult, err error) {
		bucketResponse, err := q.storage.GetBucketInfo(ctx, &apis.GetBucketInfoRequest{
			Bucket: param.BucketName,
		}, nil)
		if err != nil {
			return
		}

		domainsResponse, err := q.storage.GetBucketDomainsV3(ctx, &apis.GetBucketDomainsV3Request{
			BucketName: param.BucketName,
		}, nil)
		if err != nil {
			return
		}

		result = &oss.GetBucketResult{
			Domains: make([]string, 0, len(domainsResponse.DomainInfos)),
			Private: gconv.Bool(bucketResponse.Private),
		}

		for _, domainInfo := range domainsResponse.DomainInfos {
			if domainInfo.Domain != "" {
				result.Domains = append(result.Domains, domainInfo.Domain)
			}
		}
		return
	})
}

func (q *QiNiu) CreateBucket(ctx context.Context, param *oss.CreateBucketParam) (result *oss.CreateBucketResult, err error) {
	if _, err = q.storage.CreateBucket(ctx, &apis.CreateBucketRequest{
		Bucket: param.BucketName,
		Region: param.Region,
	}, nil); err != nil {
		return
	}

	return &oss.CreateBucketResult{}, nil
}

func (q *QiNiu) GetObject(ctx context.Context, param *oss.GetObjectParam) (result *oss.GetObjectResult, err error) {
	details, err := q.objects.Bucket(param.BucketName).Object(param.Key).Stat().NeedParts(true).Call(ctx)
	if err != nil {
		return
	}

	return &oss.GetObjectResult{
		Hash:       details.ETag,
		Size:       details.Size,
		MimeType:   details.MimeType,
		UploadedAt: gtime.New(details.UploadedAt).String(),
		ExpiredAt:  gtime.New(details.ExpireAt).String(),
	}, nil
}

func (q *QiNiu) DeleteObject(ctx context.Context, param *oss.DeleteObjectParam) (result *oss.DeleteObjectResult, err error) {
	if err = q.objects.Bucket(param.BucketName).Object(param.Key).Delete().Call(ctx); err != nil {
		return
	}

	return &oss.DeleteObjectResult{}, nil
}

func (q *QiNiu) ObjectURL(ctx context.Context, param *oss.ObjectURLParam) (result *oss.ObjectURLResult, err error) {
	bucketResult, err := q.GetBucket(ctx, &oss.GetBucketParam{
		BucketName: param.BucketName,
	})
	if err != nil {
		return
	}

	domain := ""
	if param.BucketName == q.options.BucketName {
		domain = q.options.BucketDomain
	}
	if domain == "" && len(bucketResult.Domains) > 0 {
		domain = bucketResult.Domains[grand.Intn(len(bucketResult.Domains))]
	}
	if domain != "" && !gregex.IsMatchString(`^https?://`, domain) {
		domain = "https://" + domain
	}

	url := ""
	if bucketResult.Private {
		url = storage.MakePrivateURLv2(q.credentials, domain, param.Key, time.Now().Add(q.options.PrivateURLTTL).Unix())
	} else {
		url = storage.MakePublicURLv2(domain, param.Key)
	}

	return &oss.ObjectURLResult{
		URL: url,
	}, nil
}

func (q *QiNiu) UploadToken(_ context.Context, _ *oss.UploadTokenParam) (result *oss.UploadTokenResult, err error) {
	return &oss.UploadTokenResult{
		Token: q.policy.UploadToken(q.credentials),
	}, nil
}

func (q *QiNiu) Upload(ctx context.Context, param *oss.UploadParam) (result *oss.UploadResult, err error) {
	tokenResult, err := q.UploadToken(ctx, &oss.UploadTokenParam{})
	if err != nil {
		return
	}

	file, err := param.File.Open()
	if err != nil {
		return
	}
	defer func() {
		_ = file.Close()
	}()

	err = q.uploader.UploadReader(ctx, file, &uploader.ObjectOptions{
		UpToken:     uptoken.NewParser(tokenResult.Token),
		FileName:    param.File.Filename,
		ContentType: param.File.Header.Get("Content-Type"),
		Metadata:    param.Metadata,
		CustomVars: map[string]string{
			"x:key": guid.S(),
		},
		OnUploadingProgress: func(progress *uploader.UploadingProgress) {
			if param.OnProgress != nil {
				param.OnProgress(progress.Uploaded, progress.TotalSize)
			}
		},
	}, &result)

	return
}
