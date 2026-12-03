package task

import (
	"context"

	"github.com/lowe21/lxv/pkg/crontask"
	"github.com/lowe21/lxv/pkg/redsync"

	"saas-dd-business/internal/service"
	"saas-dd-business/internal/service/dto"
)

func init() {
	crontask.SetTasker(&OrderBillingSchedule{})
}

type OrderBillingSchedule struct{}

func (o *OrderBillingSchedule) Name() string {
	return "orderBillingSchedule"
}

func (o *OrderBillingSchedule) Run(ctx context.Context) (err error) {
	mutex := redsync.Mutex("order:billing:schedule")
	if ctx, err = mutex.TryLock(ctx); err != nil {
		return nil
	}
	defer func() {
		_ = mutex.Unlock(context.WithoutCancel(ctx))
	}()

	_, err = service.Order().BillingSchedule(ctx, &dto.OrderBillingScheduleIn{})

	return
}
