// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package public

import (
	"context"

	"saas-dd-business/api/public/v1"
)

type IPublicV1 interface {
	BillingEstimate(ctx context.Context, req *v1.BillingEstimateReq) (res *v1.BillingEstimateRes, err error)
	NearbyDriver(ctx context.Context, req *v1.NearbyDriverReq) (res *v1.NearbyDriverRes, err error)
}
