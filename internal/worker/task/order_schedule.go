package task

import (
	"context"

	"github.com/lowe21/lxv/pkg/crontask"
	"github.com/lowe21/lxv/pkg/redsync"

	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func init() {
	crontask.SetTasker(&OrderSchedule{})
}

type OrderSchedule struct{}

func (o *OrderSchedule) Name() string {
	return "orderSchedule"
}

func (o *OrderSchedule) Run(ctx context.Context) (err error) {
	mutex := redsync.Mutex("order:schedule")
	if err = mutex.TryLock(ctx); err != nil {
		return nil
	}
	defer func() {
		_ = mutex.Unlock(ctx)
	}()

	_, err = service.Order().Schedule(ctx, &dto.OrderScheduleIn{})

	return
}
