// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package public

import (
	"context"

	"saas-dd-business/api/public/v1"
)

type IPublicV1 interface {
	NearbyDriver(ctx context.Context, req *v1.NearbyDriverReq) (res *v1.NearbyDriverRes, err error)
	OrderEstimate(ctx context.Context, req *v1.OrderEstimateReq) (res *v1.OrderEstimateRes, err error)
	UserWechatLogin(ctx context.Context, req *v1.UserWechatLoginReq) (res *v1.UserWechatLoginRes, err error)
}
