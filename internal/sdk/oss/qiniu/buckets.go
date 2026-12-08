package qiniu

import (
	"context"
	"fmt"
	"time"

	"golang.org/x/sync/singleflight"

	"github.com/gogf/gf/v2/os/gcache"

	"github.com/lowe21/lxv/pkg/errcode"

	"saas-dd-business/internal/sdk/oss"
)

type Buckets struct {
	cache *gcache.Cache
	ttl   time.Duration
	sf    singleflight.Group
}

func (b *Buckets) Get(ctx context.Context, bucketName string, load func(context.Context) (*oss.GetBucketResult, error)) (result *oss.GetBucketResult, err error) {
	value, err := b.cache.Get(ctx, bucketName)
	if err != nil {
		return
	}
	if value != nil {
		return value.Val().(*oss.GetBucketResult), nil
	}

	select {
	case <-ctx.Done():
		err = ctx.Err()
	case do := <-b.sf.DoChan(bucketName, func() (result any, err error) {
		ctx = context.WithoutCancel(ctx)

		result, err = load(ctx)
		if err != nil {
			return
		}
		if result != nil {
			err = b.cache.Set(ctx, bucketName, result, b.ttl)
		} else {
			err = errcode.New(errcode.ErrBusinessFailed, fmt.Sprintf("bucket is nil, name: %s", bucketName))
		}
		return
	}):
		if do.Err != nil {
			err = do.Err
		} else {
			result = do.Val.(*oss.GetBucketResult)
		}
	}

	return
}
