package task

import (
	"context"

	"github.com/lowe21/lxv/pkg/crontask"
	"github.com/lowe21/lxv/pkg/redsync"

	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func init() {
	crontask.SetTasker(&OrderTrackArchive{})
}

type OrderTrackArchive struct{}

func (o *OrderTrackArchive) Name() string {
	return "orderTrackArchive"
}

func (o *OrderTrackArchive) Run(ctx context.Context) (err error) {
	mutex := redsync.Mutex("order:track:archive")
	if ctx, err = mutex.TryLock(ctx); err != nil {
		return nil
	}
	defer func() {
		_ = mutex.Unlock(context.WithoutCancel(ctx))
	}()

	_, err = service.Order().TrackArchive(ctx, &dto.OrderTrackArchiveIn{})

	return
}
