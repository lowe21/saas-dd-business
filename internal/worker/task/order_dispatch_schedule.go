package task

import (
	"context"

	"github.com/lowe21/lxv/pkg/crontask"
	"github.com/lowe21/lxv/pkg/redsync"

	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func init() {
	crontask.SetTasker(&OrderDispatchSchedule{})
}

type OrderDispatchSchedule struct{}

func (o *OrderDispatchSchedule) Name() string {
	return "orderDispatchSchedule"
}

func (o *OrderDispatchSchedule) Run(ctx context.Context) (err error) {
	mutex := redsync.Mutex("order:dispatch:schedule")
	if ctx, err = mutex.TryLock(ctx); err != nil {
		return nil
	}
	defer func() {
		_ = mutex.Unlock(context.WithoutCancel(ctx))
	}()

	_, err = service.Order().DispatchSchedule(ctx, &dto.OrderDispatchScheduleIn{})

	return
}
