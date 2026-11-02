package public

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"saas-dd-business/api/public/v1"
)

func (c *ControllerV1) BillingEstimate(ctx context.Context, req *v1.BillingEstimateReq) (res *v1.BillingEstimateRes, err error) {
	return nil, gerror.NewCode(gcode.CodeNotImplemented)
}
